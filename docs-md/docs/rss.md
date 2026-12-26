---
created_on: 2024-12-26
---

# RSS Feed

Hanamark has built-in RSS feed generation. All pages that opt in end up in **one merged feed** (`feed.xml`), newest first.

## How It Works

1. Enable RSS globally in `config.json`.
2. Set `rss: true` in the front matter of a section's `_index.md`, or of a single page.
3. Every page that resolves to `rss: true` is added to the feed.

## Configuration

Enable RSS in your `config.json`:

```json
{
  "rss": {
    "isRssEnabled": true,
    "title": "My Blog",
    "link": "https://example.com",
    "authorName": "Your Name",
    "authorEmailID": "you@example.com",
    "rssOutputName": "feed.xml",
    "rssLimit": 15,
    "updateTitleFormat": "[updated: {{.Date}}] {{.Title}}",
    "updateDateFormat": "2006-01-02"
  }
}
```

### RSS Options

| Key | Description | Required |
|-----|-------------|----------|
| `isRssEnabled` | Enable/disable RSS generation | Yes |
| `title` | Feed title | Yes |
| `link` | Your site's base URL | Yes |
| `authorName` | Author name for feed items | No |
| `authorEmailID` | Author email | No |
| `rssOutputName` | Output filename (default: `feed.xml`) | No |
| `rssLimit` | Max items in the whole feed. `-1`, `0` or omitted = no limit; a positive number keeps only the newest N items | No |
| `updateTitleFormat` | Title of a re-announced post (see [rss_update](#re-announce-a-post-with-rss_update)). A Go template with `{{.Title}}` and `{{.Date}}`. Default: `[updated: {{.Date}}] {{.Title}}` | No |
| `updateDateFormat` | Go time layout for `{{.Date}}`. Default: `2006-01-02` | No |

## Choosing What Goes In The Feed

`rss` can be set on a section (`_index.md`) or on a single page. The value is `true` or `false`, with the same meaning in both places.

```markdown
---
rss: true
---
```

Hanamark looks for the **closest** `rss` key, starting at the page and walking up:

1. the page's own front matter
2. the `_index.md` of the page's folder
3. the `_index.md` of each parent folder, up to the root
4. if nothing sets `rss`, the page is not in the feed

The lowest level always wins, so you can switch a whole section on and still exclude single pages or sub-sections:

```
blogs/
├── _index.md              # rss: true
├── post-1.md              # in the feed
├── private-note.md        # rss: false  -> not in the feed
└── archive/
    ├── _index.md          # rss: false  -> nothing in archive/ is in the feed
    └── old-post.md
```

Things to know:

- `rss: false` only removes the page from the feed. It still appears on list pages.
- Draft pages (`draft: true`) are never in the feed, even with `rss: true`.
- A value that is not `true` or `false` fails the build and names the file.
- `created_on` is required on every page and is the date used in the feed.
- A page does not need a list page (`_index.md`) of its own to be in the feed.

### Companion files

A [companion file](/docs/content-organization.html) is a page that lives in a folder named after a sibling page, such as `paper_reading/mpr.md` next to `paper_reading.md`. Companion files stay hidden from list pages and tag pages. They **can** be in the feed. Set `rss: true` on the section above them, or on the companion file itself:

```
blogs/
├── _index.md                 # rss: true
└── 2026_09/
    ├── paper_reading.md      # in the feed
    └── paper_reading/
        ├── mpr.md            # in the feed (inherits rss: true), hidden from list pages
        └── gfs.md            # in the feed
```

## What The Feed Contains

- All pages from all sections are merged and sorted by date, newest first.
- `rssLimit` is applied **once**, after the merge. With `rssLimit: 10`, two sections of 12 posts each give 10 items, not 20.
- Each item has the page title, the clean page URL as link, and the full page HTML as content.
- `lastBuildDate` is the date of the newest item, not the time of the build. Building twice with no changes gives the same feed.
- If nothing qualifies, an empty but valid `feed.xml` is still written.

## Re-announce a Post With rss_update

Feed readers only show an item as new when they have not seen its id (`guid`) before. If you change an old post, readers never see the change. Add `rss_update` to re-announce it:

```markdown
---
title: "Dev log 3"
created_on: 2026-12-03
rss_update: 2026-12-25
---
```

| Value | Meaning |
|-------|---------|
| a date, for example `2026-12-25` | Re-announce the post on that date |
| `-1` | Use the page's updated date: `updated_on` if set, otherwise the file's modification time |
| not set | Normal post, nothing changes |

Rules:

- Any other value fails the build and names the file.
- A date earlier than `created_on` fails the build.
- A date in the future is ignored until that day.
- With `-1`, if the updated date is not later than `created_on`, there is no update.

A re-announced post is **still one item** in the feed. The old entry is replaced, not duplicated. The item changes in four ways:

| | Normal post | Re-announced post |
|---|---|---|
| Date | `created_on` | the `rss_update` date (also used for sorting) |
| Title | `Dev log 3` | `[updated: 2026-12-25] Dev log 3` |
| Description | the title | `Updated on 2026-12-25. Dev log 3` |
| `guid` | the page URL | `<url>@2026-12-25-ab12c` with `isPermaLink="false"` |

The `<link>` always stays the clean page URL. The full page HTML stays in the item body.

The `guid` is built from the URL, the update day, and 5 characters of a hash of the URL and the update time. It is deterministic: building again with no change gives the same `guid`, so readers are not notified twice. Changing the `rss_update` date, or touching the file for a `-1` post, gives a new `guid`, and readers show the post as new.

### Customising the updated title

`updateTitleFormat` is a Go `text/template`. `{{.Title}}` is the page title and `{{.Date}}` is the update date formatted with `updateDateFormat` (a [Go time layout](https://pkg.go.dev/time#pkg-constants)):

```json
"updateTitleFormat": "{{.Title}} (edited {{.Date}})",
"updateDateFormat": "02 Jan 2006"
```

Gives `Dev log 3 (edited 25 Dec 2026)`. A template that does not parse, or uses an unknown field, fails the build.

### Warning for `rss_update: -1`

Because `-1` follows the file's modification time, **any** save of the file (even a typo fix or a front matter edit) can re-announce the post. At build time Hanamark prints one line for each `-1` post that is in the feed, so a surprise is visible before you deploy:

```
rss: 2026_12/dev_log_3.html is re-announced by rss_update: -1, new date 2026-12-25
```

If you do not want that, use an explicit date. It only changes when you change it.

### What readers see

Feed readers keep every item they have already fetched, even after it drops out of the feed (for example because of `rssLimit`). So:

- Existing subscribers keep their old items, and see a re-announced post as one new item. They also still have the earlier version they already read.
- A post that you re-announce every day gives a subscriber one new item per update. Use `rss_update` only when a change is worth telling readers about.
- New subscribers only get what is in the feed file, which is at most `rssLimit` items.

## Link to Feed

Add the RSS link in your templates:

```html
<link rel="alternate" type="application/rss+xml"
      title="RSS Feed" href="/feed.xml">
```

Or add a visible link:

```html
<a href="/feed.xml">RSS Feed</a>
```

## Output

After building, `feed.xml` (or the name set in `rssOutputName`) is generated in the output root directory.

## Example Setup

### 1. config.json

```json
{
  "rss": {
    "isRssEnabled": true,
    "title": "My Tech Blog",
    "link": "https://myblog.com",
    "authorName": "John Doe",
    "rssOutputName": "feed.xml",
    "rssLimit": 10
  }
}
```

### 2. blog/_index.md

```markdown
---
rss: true
---
```

### 3. Re-announce one old post (optional)

```markdown
---
title: "Dev log 3"
created_on: 2026-12-03
rss_update: -1
---
```

### 4. Build

```bash
./hanamark build
```

The feed will be available at `output_html/feed.xml`.
