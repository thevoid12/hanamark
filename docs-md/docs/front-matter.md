---
created_on: 2024-12-26
---

# Front Matter

Front matter is YAML metadata at the top of Markdown files, enclosed by `---`.

## Basic Example

```markdown
---
created_on: 2024-01-15
updated_on: 2024-06-20
tags: ["go", "tutorial"]
draft: false
template: "custom_template.html"
rss: true
title: "example"
description: "A comprehensive guide to OpenGraph in Hanamark"
ogImage: "/static/images/opengraph-guide.png"
---

# Your Content Here
```

## Supported Fields

| Field | Type | Description | Required |
|-------|------|-------------|----------|
| `created_on` | string | Creation date | **Yes** (for single pages) |
| `updated_on` | string | Last updated date. If absent, falls back to the file's OS modification time | No |
| `tags` | array | List of tags | No |
| `draft` | boolean | If `true`, page is excluded from build | No |
| `template` | string | Custom template path (relative to templates dir) | No |
| `rss` | boolean | Include the page in the RSS feed. On `_index.md` it applies to the whole section; on a single page it applies to that page. The closest level wins, see [RSS Feed](/docs/rss.html) | No |
| `rss_update` | date or `-1` | Re-announce an already published page in the RSS feed on that date. `-1` follows the updated date (`updated_on`, else file modification time). See [RSS Feed](/docs/rss.html) | No |
| `title` | string | Custom title for document (overrides H1) | No |
| `description` | string | Description for meta tags (OpenGraph, Twitter) | No |
| `ogImage` | string | Custom image URL for social media previews | No |
| `first_image_preset` | string | Set to `banner` to opt the page's first Markdown image into the banner image preset (eager loading, high fetch priority). Any other value, or omitting the field, uses the default `content` preset | No |

## rss and rss_update

`rss` works on any page, not only on `_index.md`. A page value beats its section's value, and a sub-section beats its parent:

```markdown
---
created_on: 2026-09-21
rss: true
---
```

`rss_update` re-announces a page that readers have already seen. The page stays one item in the feed, with a new date, a title like `[updated: 2026-12-25] My post` and a new `guid`:

```markdown
---
created_on: 2026-12-03
rss_update: 2026-12-25
---
```

Use `rss_update: -1` to use the page's updated date instead of a fixed date. See [RSS Feed](/docs/rss.html) for the full rules.

## updated_on

Use `updated_on` to explicitly set the last updated date of a page. This is especially useful when files are copied to a new machine (which resets OS modification times):

```markdown
---
created_on: 2024-01-15
updated_on: 2024-06-20
---
```

If `updated_on` is not set, hanamark falls back to the file's OS modification time.

## Date Formats

Hanamark supports multiple date formats for both `created_on` and `updated_on`:

### ISO 8601

```yaml
created_on: 2024-01-15
created_on: 2024-01-15T10:30:00Z
created_on: 2024-01-15 10:30:45
```

### Slash-separated

```yaml
created_on: 2024/01/15
```

### Human-friendly

```yaml
created_on: 15-01-2024
created_on: 15/01/2024
created_on: 15 Jan 2024
created_on: 15 January 2024
```

### With Time

```yaml
created_on: 15 Jan 2024 10:30
created_on: 15 January 2024 10:30
```

### Compact

```yaml
created_on: 20240115
```

## Draft Mode

Mark a post as draft to exclude it from the build:

```markdown
---
created_on: 2024-01-20
draft: true
---

# Work in Progress

This post won't appear in the build.
```

## First Image Preset

Opt a page's very first Markdown image into the `banner` image preset (eager loading, high fetch priority — meant for hero/above-the-fold images):

```markdown
---
created_on: 2026-01-25
first_image_preset: banner
---

![Hero image](./assets/hero.jpg)
```

Every other image on the page still uses the default `content` preset. See [Image Optimization](/docs/image-optimization.html) for full details, including per-image overrides.

## Custom Templates

Override the default template for a specific page:

```markdown
---
created_on: 2024-01-25
template: "blog/featured_post.html"
---

# Featured Article

This uses a custom template.
```
