# -*- coding: utf-8 -*-
"""Generate go-src/api/MIVYA_ROVEYA_MAPPING.md. Run: python go-src/api/sofie/gen_mivya_roveya_md.py"""
from pathlib import Path

from gen_sofie import APIS, ROOT, mivya_module, mivya_names, roveya_module, roveya_names

OUT = ROOT.parent / "MIVYA_ROVEYA_MAPPING.md"


def main():
    rows = []
    for old, auth, _fn, summary, mod, act in APIS:
        mm, ma = mivya_names(mod, act)
        rm, ra = roveya_names(mod, act)
        auth_zh = "需要登录" if auth == "yes" else "免登录"
        if old == "/sysInfo/cfg":
            old_url = "GET /sysInfo/cfg"
        else:
            old_url = f"POST {old}"
        rows.append(
            (
                summary,
                auth_zh,
                old_url,
                mm,
                ma,
                f"POST /mivya/{mm}/{ma}",
                rm,
                ra,
                f"POST /roveya/{rm}/{ra}",
            )
        )

    sofie_mods = sorted({mod for *_, mod, _ in [(o, a, f, s, m, ac) for o, a, f, s, m, ac in APIS]})

    lines = [
        "# Mivya ↔ Roveya App 接口对照表",
        "",
        "> 数据来自 `gen_sofie.py` 映射表。修改后执行：",
        "> `python go-src/api/sofie/gen_mivya_roveya_md.py`（或随 `gen_sofie.py` 一并生成）",
        "",
        "- 旧 App 路径仍可用；**请求体字段**默认与旧接口相同。",
        "- Mivya：`POST /mivya/{模块}/{动作}`",
        "- Roveya：`POST /roveya/{模块}/{动作}`（动作名 = Mivya 动作加 `rv` 前缀；同名时追加 Roveya 模块名）",
        "- `/sysInfo/cfg` 旧接口为 **GET**；Mivya / Roveya 为 **POST**。",
        "",
        "| 说明 | 鉴权 | 旧 URL | Mivya 模块 | Mivya 动作 | Mivya URL | Roveya 模块 | Roveya 动作 | Roveya URL |",
        "| --- | --- | --- | --- | --- | --- | --- | --- | --- |",
    ]
    for row in rows:
        summary, auth_zh, old_url, mm, ma, mivya_url, rm, ra, rov_url = row
        lines.append(
            f"| {summary} | {auth_zh} | `{old_url}` | `{mm}` | `{ma}` | `{mivya_url}` | `{rm}` | `{ra}` | `{rov_url}` |"
        )
    lines.append(
        "| AppsFlyer 购买阶段 | 需要登录 | （无旧路径） | `tracker` | `signalAppsFlyerPurchaseStage` | "
        "`POST /mivya/tracker/signalAppsFlyerPurchaseStage` | `trace` | `rvSignalAppsFlyerPurchaseStage` | "
        "`POST /roveya/trace/rvSignalAppsFlyerPurchaseStage` |"
    )

    lines.extend(
        [
            "",
            "## 模块名对照（Sofie → Mivya / Roveya）",
            "",
            "| Sofie | Mivya | Roveya |",
            "| --- | --- | --- |",
        ]
    )
    for sm in sofie_mods:
        lines.append(f"| `{sm}` | `{mivya_module(sm)}` | `{roveya_module(sm)}` |")

    lines.extend(
        [
            "",
            "## 文档与 OpenAPI",
            "",
            "- 各自完整说明：`go-src/api/mivya/README.md`、`go-src/api/roveya/README.md`",
            "- 本地 Apifox： `config/local` 中 `mivyaOpenapiPath` / `roveyaOpenapiPath`（测试/正式勿配置）",
            "- 标题/游戏：`browseTitles` / `openTitle` 等在 OpenAPI 中将 `gameCode` 展示为 `titleCode`",
            "- 主播相册视频：上传/列表/解锁见上述 README 文末补充说明",
            "",
        ]
    )

    OUT.write_text("\n".join(lines), encoding="utf-8")
    print(f"wrote {OUT} ({len(rows)} api rows)")


if __name__ == "__main__":
    main()