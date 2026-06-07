---
source_url: https://github.com/owner/repo/discussions/789
type: discussion
number: 789
title: "如何配置 GITHUB_TOKEN？"
state: open
author: newbie
created_at: 2026-02-01 08:00
comments_count: 2
is_answered: true
generated_by: issue2md
generated_at: 2026-06-07 14:00
---

# 如何配置 GITHUB_TOKEN？

> **#789** · Discussion · 🟢 Open
> 作者 @newbie · 创建于 2026-02-01 08:00

请问怎么设置 token 来提高限流？

> [!IMPORTANT]
> ### ✅ 已采纳答案 — @maintainer · 2026-02-01 09:15
>
> 设置环境变量 `export GITHUB_TOKEN=ghp_xxx` 即可。

---

## 评论 (2)

### @maintainer · 2026-02-01 09:15

设置环境变量 `export GITHUB_TOKEN=ghp_xxx` 即可。

---

### @other · 2026-02-01 10:00

补充：也可以写进 `.zshrc`。
