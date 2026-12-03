/** CMS 统一按服务器时区 UTC+0 展示与筛选时间 */

function pad2(n: number): string {
    return String(n).padStart(2, '0')
}

export function parseServerDateInput(value: string | number | Date): Date | null {
    if (value instanceof Date) {
        return Number.isNaN(value.getTime()) ? null : value
    }
    if (typeof value === 'number') {
        const ms = value < 1e12 ? value * 1000 : value
        const date = new Date(ms)
        return Number.isNaN(date.getTime()) ? null : date
    }
    const naive = value.match(/^(\d{4}-\d{2}-\d{2})[ T](\d{2}:\d{2}:\d{2})(\.\d+)?$/)
    if (naive) {
        const date = new Date(`${naive[1]}T${naive[2]}${naive[3] ?? ''}Z`)
        return Number.isNaN(date.getTime()) ? null : date
    }
    const date = new Date(value)
    return Number.isNaN(date.getTime()) ? null : date
}

function formatUtcDateTimeParts(date: Date): string {
    return `${date.getUTCFullYear()}-${pad2(date.getUTCMonth() + 1)}-${pad2(date.getUTCDate())} ${pad2(date.getUTCHours())}:${pad2(date.getUTCMinutes())}:${pad2(date.getUTCSeconds())}`
}

function formatUtcDateOnlyParts(date: Date): string {
    return `${date.getUTCFullYear()}-${pad2(date.getUTCMonth() + 1)}-${pad2(date.getUTCDate())}`
}

function formatUtcDateOnlyFromMs(ms: number): string {
    const date = new Date(ms)
    return formatUtcDateOnlyParts(date)
}

/** 展示服务器下发的时间，按偏移分钟换算（0 为 UTC+0） */
export function formatServerDateTimeInOffset(
    value: string | number | Date | null | undefined,
    offsetMinutes: number,
): string {
    if (value == null || value === '') {
        return '-'
    }
    const date = parseServerDateInput(value)
    if (!date) {
        return '-'
    }
    const shifted = new Date(date.getTime() + offsetMinutes * 60 * 1000)
    return formatUtcDateTimeParts(shifted)
}

/** 所选时区某日 00:00:00 对应的 UTC 时间，格式 YYYY-MM-DD HH:mm:ss */
export function localDateStartToUtcDateTime(dateStr: string, offsetMinutes: number): string {
    return shiftLocalDateToUtc(dateStr, offsetMinutes, 0)
}

/** 所选时区次日 00:00:00 对应的 UTC 时间，作为结束边界（不含） */
export function localDateEndExclusiveToUtcDateTime(dateStr: string, offsetMinutes: number): string {
    return shiftLocalDateToUtc(dateStr, offsetMinutes, 1)
}

/** 所选时区某日 00:00:00 的 UTC Unix 秒 */
export function localDateStartToUtcUnix(dateStr: string, offsetMinutes: number): number {
    return utcDateTimeTextToUnix(localDateStartToUtcDateTime(dateStr, offsetMinutes))
}

/** 所选时区当日 23:59:59 的 UTC Unix 秒 */
export function localDateEndInclusiveToUtcUnix(dateStr: string, offsetMinutes: number): number {
    const exclusive = utcDateTimeTextToUnix(localDateEndExclusiveToUtcDateTime(dateStr, offsetMinutes))
    return exclusive > 0 ? exclusive - 1 : 0
}

function utcDateTimeTextToUnix(text: string): number {
    if (!text) {
        return 0
    }
    const ms = Date.parse(`${text.replace(' ', 'T')}Z`)
    return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000)
}

function shiftLocalDateToUtc(dateStr: string, offsetMinutes: number, addDays: number): string {
    const parts = dateStr.split('-').map((part) => Number(part))
    if (parts.length !== 3 || parts.some((part) => !Number.isFinite(part))) {
        return ''
    }
    const [year, month, day] = parts
    const utcMs = Date.UTC(year, month - 1, day + addDays) - offsetMinutes * 60 * 1000
    return formatUtcDateTimeParts(new Date(utcMs))
}

/** 展示服务器下发的时间（UTC+0） */
export function formatServerDateTime(value: string | number | Date | null | undefined): string {
    if (value == null || value === '') {
        return '-'
    }
    const date = parseServerDateInput(value)
    if (!date) {
        return '-'
    }
    return formatUtcDateTimeParts(date)
}

/** CSV 等导出场景：UTC 时间，不带后缀 */
export function formatServerDateTimeForExport(value: string | number | Date | null | undefined): string {
    if (value == null || value === '') {
        return ''
    }
    const date = parseServerDateInput(value)
    if (!date) {
        return ''
    }
    return formatUtcDateTimeParts(date)
}

/** 仅日期部分（UTC+0），如 2025-08-27 */
export function formatServerDateOnly(value: string | number | Date | null | undefined): string {
    if (value == null || value === '') {
        return '-'
    }
    const date = parseServerDateInput(value)
    if (!date) {
        return '-'
    }
    return formatUtcDateOnlyParts(date)
}

/** 日期筛选：UTC 当天 00:00:00 的 Unix 秒 */
export function toServerDayStartUnix(dateStr: string): number {
    return Math.floor(Date.parse(`${dateStr}T00:00:00.000Z`) / 1000)
}

/** 日期筛选：UTC 当天 23:59:59 的 Unix 秒 */
export function toServerDayEndUnix(dateStr: string): number {
    return Math.floor(Date.parse(`${dateStr}T23:59:59.000Z`) / 1000)
}

/** UTC 本周一至周日（YYYY-MM-DD），与后端 WeekDateRange 在 UTC 服务器上一致 */
export function getServerWeekDateRange(ref: Date = new Date()): { start: string; end: string } {
    const day = ref.getUTCDay()
    const diff = day === 0 ? -6 : 1 - day
    const startMs = Date.UTC(ref.getUTCFullYear(), ref.getUTCMonth(), ref.getUTCDate() + diff)
    const endMs = startMs + 6 * 86400000
    return {
        start: formatUtcDateOnlyFromMs(startMs),
        end: formatUtcDateOnlyFromMs(endMs),
    }
}

/** UTC 上周一至上周日（YYYY-MM-DD） */
export function getServerLastWeekDateRange(ref: Date = new Date()): { start: string; end: string } {
    const thisWeek = getServerWeekDateRange(ref)
    const thisStartMs = Date.parse(`${thisWeek.start}T00:00:00.000Z`)
    const lastStartMs = thisStartMs - 7 * 86400000
    const lastEndMs = lastStartMs + 6 * 86400000
    return {
        start: formatUtcDateOnlyFromMs(lastStartMs),
        end: formatUtcDateOnlyFromMs(lastEndMs),
    }
}

/** 当前 UTC 时间 + N 天，用于默认表单值 */
export function formatServerNowPlusDays(days: number): string {
    return formatUtcDateTimeParts(new Date(Date.now() + days * 86400000))
}

/** Date 对象格式化为 UTC 日期 YYYY-MM-DD */
export function formatServerDateStringFromDate(date: Date): string {
    return formatUtcDateOnlyParts(date)
}

/** Date 对象格式化为 UTC 日期时间（无后缀，供表单默认值） */
export function formatServerDateTimeFromDate(date: Date): string {
    return formatUtcDateTimeParts(date)
}
