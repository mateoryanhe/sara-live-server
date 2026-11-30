import {definePageMessagesFromEn} from './_define'

const zh = {
  tipTitle: '分人群搭讪话术',
  tipLine1: '本页与「观众上线主播招呼」无关，仅维护分层话术库；后续再接入自动分段与下发。',
  tipLine2: '话术语种由右上角语言切换决定：选 English 编辑英文，选 Indonesia 编辑印尼语；其他界面语言可浏览结构但不可保存话术。',
  tipLine3: '每个人群最多 50 条，单条不超过 1024 字符；保存时只写入当前语种字段，风格标签与分层绑定供后续逻辑使用。',
  editLangTag: '当前话术语种',
  editLangUnsupported: '请切换为 English 或 Indonesia',
  segmentSection: '人群分层',
  styleLabel: '绑定风格',
  linesLabel: '话术列表',
  linePlaceholder: '输入一条话术',
  addLine: '添加一条',
  bulkImport: '批量粘贴',
  bulkImportPlaceholder: '每行一条话术，空行忽略',
  applyBulk: '应用到当前分层',
  emptyLines: '暂无话术，可添加或批量粘贴',
  lineCount: '共 {count} 条',
  saveAll: '保存全部分层',
  saveSuccess: '话术已保存',
  saveNeedLang: '请先将右上角语言切换为 English 或 Indonesia 再保存',
} as const

const en: Record<keyof typeof zh, string> = {
  tipTitle: 'Segmented pickup scripts',
  tipLine1: 'Independent from audience online greet; segment routing comes later.',
  tipLine2: 'Script locale follows the header: English edits EN, Indonesia edits ID. Other UI locales are view-only for scripts.',
  tipLine3: 'Up to 50 lines per segment, 1024 chars each. Save writes only the active script locale; style tags are for future routing.',
  editLangTag: 'Script locale',
  editLangUnsupported: 'Switch header to English or Indonesia',
  segmentSection: 'User segment',
  styleLabel: 'Style tag',
  linesLabel: 'Scripts',
  linePlaceholder: 'One script line',
  addLine: 'Add line',
  bulkImport: 'Bulk paste',
  bulkImportPlaceholder: 'One line per script',
  applyBulk: 'Apply to this segment',
  emptyLines: 'No scripts yet',
  lineCount: '{count} line(s)',
  saveAll: 'Save all segments',
  saveSuccess: 'Scripts saved',
  saveNeedLang: 'Switch header to English or Indonesia before saving',
}

export const userSegmentGreetScriptMessages = definePageMessagesFromEn(zh, en)