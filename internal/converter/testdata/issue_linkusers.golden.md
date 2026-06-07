---
source_url: https://github.com/owner/repo/issues/123
type: issue
number: 123
title: "登录页在 Safari 下样式错乱"
state: open
author: octocat
created_at: 2026-01-15 09:30
comments_count: 2
generated_by: issue2md
generated_at: 2026-06-07 14:00
---

# 登录页在 Safari 下样式错乱

> **#123** · Issue · 🟢 Open
> 作者 [@octocat](https://github.com/octocat) · 创建于 2026-01-15 09:30

在 Safari 16 下，登录按钮被遮挡了，截图如下：

![bug screenshot](https://user-images.githubusercontent.com/xxx/yyy.png)

---

## 评论 (2)

### [@alice](https://github.com/alice) · 2026-01-16 10:05

我也复现了，应该是 `flex` 兼容性问题。

---

### [@bob](https://github.com/bob) · 2026-01-17 11:20

已提交修复 PR，等 review。
