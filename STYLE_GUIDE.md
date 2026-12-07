# Wrapperr UI style guide

This is the reference for every change to the Wrapperr interface (`web/`).
It describes the current look and makes it binding.

**The rule:** a UI change either follows this guide or updates it in the same
pull request. If a change needs something the guide does not cover, add it
here. If it goes against the guide on purpose, change the guide and say why
in the PR. If you find code that goes against the guide, fix it (or the
guide) in the same PR, or open an issue for it.

When the guide and the code disagree, the guide wins for new code. Don't copy
an old pattern from a nearby file if the guide says otherwise.

---

## 1. Identity

Wrapperr is a festive, year-end gift: warm, playful and a little cheeky (the
default copy jokes about the user's habits). The look is a **flat, warm
palette with soft, see-through dark panels framed in yellow**, with yellow
action buttons and flat illustrations. Everything is **centred**.

There are two surfaces. They share the same palette, font and parts, but they
have different jobs:

| Surface | Pages | Stylesheet | Job |
|---|---|---|---|
| **Wrapped** (public) | front page `/`, wrapped page, share links | `web/assets/css/wrapped.css` | Show the user's year. Big type, lots of air, colour changes per section. |
| **Admin** | `/admin`, `/admin/tautulli`, `/admin/settings`, `/admin/customization`, `/admin/caching`, `/admin/logs`, `/admin/users` | `web/assets/css/admin.css` | Set up the server. One dense panel of form fields on a green page. |

A new page belongs to one of the two surfaces and uses that surface's
stylesheet. Don't add a third stylesheet or a CSS framework.

---

## 2. Colour

### 2.1 Tokens

The palette is defined as CSS custom properties in `:root` at the top of
**both** stylesheets. The two `:root` blocks must stay identical: a token added
to one goes into the other too.

| Token | Value | Role |
|---|---|---|
| `--yellow` | `#F9C74F` | **The accent.** Buttons, panel borders, table borders, badges. The only colour used for actions. |
| `--white` | `#f1f1f1` | Text on dark and coloured surfaces. Input backgrounds. |
| `--black` | `#181818` | Text on yellow, white, light blue and medal backgrounds. Also the wrapped page's base `body` colour. |
| `--charcoal` | `#414141` | Solid dark surface: tables, user list, modal, loading screen, wrapped outro section. |
| `--grey` | `#d3d3d3` | Neutral (idle) result button, modal close cross. |
| `--charcoal-accent-red/green/blue` | `65` each | Channels of `--charcoal` for `rgba(..., 0.75)`, the **panel** fill. |
| `--red` | `#F94144` | Error, inactive, failed. First wrapped section (intro). |
| `--orangered` | `#F3722C` | Wrapped movies section. |
| `--orangeyellow` | `#F8961E` | Wrapped shows section. |
| `--mango` | `#F9844A` | Wrapped music section. Front-page background (behind the optional winter photo). |
| `--pistach` | `#90BE6D` | Admin page background. Wrapped server-wide section. |
| `--green` | `#43AA8B` | Success, active, "test passed". |
| `--blue` | `#277DA1` | Border of the admin info box. Customization group "singular". |
| `--lightblue` | `#71d2fc` | Fill of the admin info box. |
| `--queenblue` | `#577590` | Customization group "plural" (the default `.form_block`). |
| `--cadetblue` | `#4D908E` | Customization group "none". |

Two fixed colour sets are allowed outside the tokens because they mean one
specific thing:

- **Medals** for the top three rows of a leaderboard: gold `#d4af37`, silver
  `#C0C0C0`, bronze `#cd7f32` (`.gold`, `.silver`, `.bronze`).
- **Decade chart** bars: `rgba(100,150,200,0.7)` normal,
  `rgba(255,200,50,0.8)` peak year, `rgba(80,80,80,0.3)` no data.

### 2.2 Rules

- Use `var(--token)` for every colour. No new hex, `rgb()` or named colours
  (`white`, `lightgrey`) in CSS or JS. If you need a new colour, add a token
  to both `:root` blocks and to the table above.
- **Yellow means "you can act here".** Don't use it for decoration or for
  headings.
- **Green/red mean success/failure.** Use them for state only (badges, button
  result, log lines). Don't use red for decoration. On wrapped pages, red is
  also the intro section colour. That's a section colour, not a state.
- Page background per surface: admin = `--pistach`; front page = `--mango`
  under `#background_image` (blurred 8px, winter photo when the winter theme
  is on); wrapped page = the section colour (2.3).

### 2.3 Wrapped section sequence

The wrapped page's `body` background changes to match the section on screen
(`update_background_color` in `get_stats.js`, `.color-*` classes, 1s
transition). Each `.boks` section declares `data-color`. The order is fixed:

| Section | `data-color` |
|---|---|
| Intro | `red` |
| Movies | `orangered` |
| Shows | `orangeyellow` |
| Music | `mango` |
| Server-wide stats | `pistach` |
| Outro | `charcoal` |

A new section takes the colour of the group it belongs to. A new kind of
section gets a new token and a new `.color-*` class, inserted in order.

### 2.4 Contrast

Measured (WCAG ratio):

| Pairing | Ratio | Use |
|---|---|---|
| `--white` on panel over any section/page colour | 5.9–7.4 | ✅ Body text |
| `--white` on `--charcoal` | 9.0 | ✅ Body text |
| `--black` on `--yellow` | 11.3 | ✅ Buttons, badges |
| `--black` on `--lightblue` | 10.4 | ✅ Info box |
| `--white` on bare section colour (red 3.2, orangered 2.6, mango 2.2, orangeyellow 2.0, pistach 1.9) | ≤3.2 | ⚠️ Large headings **with** the text shadow only |
| `--white` on gold / silver / bronze | 1.9 / 1.6 / 2.8 | ❌ Use `--black` |
| `--red` on admin panel | 1.9 | ❌ Never as text colour on a panel |

So:

- Body text, numbers and lists always sit **inside a panel**. Text set
  straight on a section colour is limited to the section heading block
  (`h1`/`h2`/`h3`, plus the intro/outro lines), and keeps the shadow
  `1px 1px 2px #555`.
- Text on yellow, white, light blue or medal colours is `--black`.
- State text (errors) goes on a light surface or in a badge, not as red
  text on a dark panel.

---

## 3. Typography

- **One family: Roboto**, regular (400), from Google Fonts (`<link>` in each
  HTML page; allowed by the CSP in `middlewares/headers.go`). The fallback is
  `sans-serif`. Don't add other families. The only exception is the
  snowflake glyphs, which use Arial.
- Only weight 400 is loaded. Bold is the browser's synthetic bold, used
  for headings and `<b>`. Don't use other weights.
- Everything is **centre-aligned** except inside list rows (see 5.9).
- Sizes are in `em`.

### Wrapped scale (`wrapped.css`)

| Element | Size | Weight | Notes |
|---|---|---|---|
| `h1` | 2.5em | bold | Section title, app name on front page. Line-height 110%. |
| `h2` | 2em | normal | Section subtitle. |
| `h3` | 1.5em | bold | Heading inside a panel, e.g. "Shareable link". |
| `p` | 1.25em | normal | Body text, and the third line (quip) under a section title. |
| `.status` panel text | 1.25em | normal | Panel body. |
| `.status-title` | 1.25em (of panel) | normal | Title inside a top-list panel. |
| Button label (`.btn-label`) | 1em | normal | `--black`. |
| `.warning` | 0.75em | normal | Small notes. |
| Footer links | 0.75em | normal | |

### Admin scale (`admin.css`)

| Element | Size | Weight | Notes |
|---|---|---|---|
| `h1` | 3em | bold | Page title: `"<application name> Setup"`. One per page. |
| `h2` | browser default (1.5em) | bold | Form title: "Admin login", "Create admin". |
| `h3` | 1.5em | bold | Section title inside a page, e.g. "Multi-factor authentication". |
| `label` | 1em | normal | Above its field. |
| `.form-control` | 1.1em | normal | Inputs, selects, buttons. |
| Button label (`.btn-label`) | 1.25em | normal | `--black`. |
| `.form-note` | 1.25em | normal | A line of explanation inside a form ("MFA is enabled..."). |

### Emphasis in sentences

In generated sentences on the wrapped page, the **data** is bold and the
framing is plain: `<b>The Last Cartographer</b> (2011)`, `<b>51 days, 21
hours and 54 minutes</b>`. The year in brackets stays regular. Don't bold
framing words, and don't use italics, colour or capitals for emphasis.

---

## 4. Layout and spacing

### 4.1 Wrapped pages

```
┌──────────────────────── body (section colour) ────────────────────────┐
│                         padding-top 25em                               │
│                          h1  Movies!                                   │
│                  h2  You watched 21 movies...                          │
│                         h3  (quip)                                     │
│  ┌─ .boks3 (flex, wrap, centred) ─────────────────────────────────┐    │
│  │ ┌ .boks2 30em ┐   ┌ .boks2 30em ┐   ┌ .boks2 30em ┐            │    │
│  │ │ [Sort btn]  │   │ ┌─.status──┐ │   │             │            │    │
│  │ │ ┌.status──┐ │   │ │ text     │ │   │             │            │    │
│  │ │ │ list    │ │   │ │ poster / │ │   │             │            │    │
│  │ │ └─────────┘ │   │ │ illus.   │ │   │             │            │    │
│  │ └─────────────┘   │ └──────────┘ │   └─────────────┘            │    │
│  └────────────────────────────────────────────────────────────────┘    │
│                        padding-bottom 25em                             │
└────────────────────────────────────────────────────────────────────────┘
```

- A section is a full-width `.boks.section` with `data-color`, padded `25em`
  top and bottom (intro and outro add `.section-bookend`: `15em`). The big gaps are on purpose: one section
  at a time fills the screen while the background changes colour.
- Heading block first (`h1`, `h2`, optional `p` quip), then a `.boks3` row of
  `.boks2` columns (30em, max 100%, padding 2em) that wraps on narrow screens.
- Each column holds one `.status` panel (`.status.fact-panel` for a single
  fact), optionally with its sort button above it. A column that stacks
  several panels is `.boks2.boks2-flush`.
- A section with **nothing to show** (0 movies, shows or tracks) keeps the
  same shape: heading block, then one fact panel with `bored.svg`
  (`empty_section_html()` in `get_stats.js`).
- **Intro and outro** are two columns: illustration on the left
  (`.illustration-full`), `h1` + `h2` on the right (`.bookend-text`). The
  outro's buttons sit below in `.section-actions`.
- Front page: a single centred 30em column (`.front-column`): gift
  illustration (12.5em, a link home, `.front-gift`), intro text, one `.status` panel with the app name as `h1`,
  the field or Plex button, then results.

### 4.2 Admin pages

```
┌──────────────────────── body (--pistach) ─────────────────────────────┐
│ ┌─ .content panel, 90% wide, 0.25em yellow border ──────────────────┐ │
│ │                h1  Wrapperr Setup                                 │ │
│ │                [ Return ]                                         │ │
│ │ ───────────────────────── hr ──────────────────────────────────── │ │
│ │     label          label          label                           │ │
│ │   [ input ]      [ input ]      [ input ]     ← .form-group, 18em  │ │
│ │                 label   label                                     │ │
│ │                  [✓]     [✓]                  ← checkboxes        │ │
│ │ ───────────────────────── hr ──────────────────────────────────── │ │
│ │              [ ✓ Save ]                       ← primary action    │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                     ( Wrapperr | Admin | GitHub )                     │
└────────────────────────────────────────────────────────────────────────┘
```

- One `.content` panel per page. Inside it: the `h1`, then the page body in
  `#setup` (built by the page's JS).
- Every sub-page starts with a **Return** button back to `/admin`,
  then an `<hr>`: `adminPageHeaderHtml()` in `adminFunctions.js`.
- Fields are `.form-group` blocks that flow inline (up to three per row on
  desktop, one per row on mobile). A `.form-group.newline` forces its own
  row. Use it for `<hr>`, notices, errors and buttons.
- Group related fields between `<hr>` separators (each in a
  `.form-group.newline`). The rule separates topics. Don't use it as decoration.
- The page's **primary action** (Save, `done.svg`) is the last element, with
  its result line (`adminFormMessageHtml(id)`) just above it. Put any "clear
  cache now" checkboxes for that save above those.
- The landing page `/admin` is a menu: "Admin settings" and "Sign out" side
  by side in `.admin-button-group`, an `<hr>`, then one button per sub-page.

### 4.3 Spacing and shape

- Spacing is in `em`, in steps of `0.25em`; `0.5em` is the usual gap
  (form-group padding, panel padding, button margin).
- Corner radius, two values per surface. **Wrapped:** `0.5em` for everything
  (panels, buttons, inputs, notices, messages, chart frame). **Admin:**
  `0.5em` for containers (main panel, footer, info box, customization
  groups) and `0.25em` for controls (inputs, buttons, badges, tables, modal,
  messages). Images keep their own: `4px` poster thumbnails, `8px` big
  posters, `1.5em` the spinner square. Don't add new radius values.
- Panel shadow: `0 2px 2px 0 rgba(0,0,0,.2), 0 1px 1px 0 rgba(0,0,0,.19)`.
  Posters: `0 2px 4px rgba(0,0,0,.2)` (thumb), `0 4px 8px rgba(0,0,0,.3)` (big).
  No other shadows.

### 4.4 Responsive

- Every page must work at **390px wide** with no horizontal scroll, as well
  as at desktop width. Widths are fixed `em` values capped by
  `max-width: 100%`, and flex rows wrap.
- The only breakpoint is `@media (max-width: 768px)` in `wrapped.css`
  (smaller posters). Add rules to that block instead of creating new
  breakpoints.

---

## 5. Components

### 5.1 Panel

The main container on both surfaces.

| | Wrapped `.status` | Admin `.content` |
|---|---|---|
| Fill | `rgba(charcoal, 0.75)` | same |
| Border | `0.12em solid var(--yellow)` | `0.25em solid var(--yellow)` |
| Radius | `0.5em` | `0.5em` |
| Text | `--white` | `--white` |

The see-through fill takes on the page colour (brown on mango, olive on
pistach, maroon on red). That's intended. Nested surfaces inside a panel
(tables, user list, modal) use solid `--charcoal` with a 1px yellow border.

### 5.2 Button

Build buttons with `buttonHtml()` (`functions.js`), never by hand:

```js
buttonHtml({label: "Save", icon: "done.svg", id: "save_button", action: "save", type: "submit"})
// <button class="form-control btn" type="submit" id="save_button" name="save_button" data-action="save">
//   <img src=".../assets/done.svg" class="btn_logo" alt=""><span class="btn-label" id="save_button_text">Save</span>
// </button>
```

- Yellow fill, black label, no border, an icon to the **left** of the label
  (`.btn_logo`, 1em, 0.5em gap). Every button has an icon.
- Width: full `.form-control` width (admin 18em capped at the panel width,
  wrapped 100% of its column). The wrapped **sort toggle** is the one compact
  variant: `className: "btn-compact"`.
- **Disabled:** set only the `disabled` property (`setButtonEnabled(id, on)`);
  `.btn:disabled` dims it to 50%. Disable a button while its request is
  running. Don't set `style.opacity`.
- **Result button** (Tautulli "Test connection"): `.btn-neutral` (`--grey`)
  while idle, then `.btn-success` (`--green`) or `.btn-failure` (`--red`),
  with the reason in a form message under it.
- **Needs setup:** on the admin menu, a page that still has to be filled in
  gets `.btn-needs-setup` (dashed `--red` border).
- **Icon-only** buttons (`iconButtonHtml()`, class `.icon-btn`) are allowed
  only in table rows (yellow 2em square) and in the share-link bar (bare
  icon). `title` is required and doubles as the `aria-label`.
- The label is `<span class="btn-label">`. `<p2>` is gone; don't bring it
  back.

### 5.3 Icon set

Icons are single-colour black SVGs in `web/assets/`. One meaning per icon:

| Icon | Meaning |
|---|---|
| `done.svg` | Confirm / submit / save / log in / unwrap |
| `close.svg` | Sign out, close |
| `trash.svg` | Delete, remove (destructive only) |
| `restart.svg` | Return / go back |
| `share.svg` | Create or copy a share link |
| `config.svg` | Open a settings page |
| `tweak.svg` | Change how something is shown: sort toggle, expand custom text |
| `synchronize.svg` | Refresh, sync, test connection |
| `plus.svg` | Add |
| `download.svg` | Cache / fetch data |
| `document.svg` | Log, history |
| `users.svg` | Users |
| `about.svg` | Info / explanation |
| `external-link.svg` | Opens something outside the page (Plex sign-in, open a share link) |
| `gift_icon.svg` | View a user's wrapped page |

Icons are drawn as glyphs (paths, a 24×24 viewBox), not converted from
coloured artwork: they must read at 1em.

A new meaning gets a new icon in the same style (flat, black, square
viewBox) and a row in this table.

### 5.4 Form field

```html
<div class="form-group">
  <label for="x" title="Longer explanation.">Short label:</label>
  <input type="text" class="form-control" id="x" />
</div>
```

- The label sits **above** the field, centred, ends with a colon, and has a
  `title` with the longer explanation. Optional fields add ` (Optional)`.
  Fields that need a restart add `(requires restart)`.
- Inputs: white fill, no border, centred text, admin 18em / wrapped 100%.
- Selects and date pickers (`select.form-control`,
  `input[type=datetime-local]`) look like text inputs: white fill, same
  width and size.
- Multi-line text: `<textarea class="form-control">` (add `.textarea-tall`
  for the 5-line front-page texts).
- Checkboxes: inside the label, under the text, scaled 1.5×, ticked in
  `--yellow` (`accent-color`).
- The label wraps (or is closed right after) its field. Don't put `<br>`
  after a field: `.form-group` padding is the spacing. To end a row of
  inline fields without adding space, use `<div class="row-break"></div>`.
- The result of a form goes in a **form message** (5.5) above the submit
  button, set with `showFormMessage(id, text, state)`.

### 5.5 Notices

- **Admin info box** (`.warning` in `admin.css`): `--lightblue` fill, 2px
  `--blue` border, black text, max 25em, centred, starting with `!<br>`.
  Put it directly above the setting it is about.
- **Wrapped note** (`.warning` in `wrapped.css`): small yellow box with black
  0.75em text, for short notes inside a panel.
- **Form message** (`.form-message`, both stylesheets): the result of an
  action. A `--white` box with black text and a 0.3em left bar: `--red`
  for errors (`.form-message-error`), `--green` for success
  (`.form-message-success`). It's hidden while empty. Always set it with
  `showFormMessage()`, which uses `textContent`.

### 5.6 Tables (admin logs, caching)

A real `<table class="data-table">` inside a `.table-scroll` box (1px yellow
border, max 15em high, scrolls both ways; `.table-scroll-tall` drops the
height limit). Header rows go in `<thead>`; header cells are centred and stay
at the top while the box scrolls. Cells are solid `--charcoal`, 1px yellow
borders, white text, 0.25em padding. Data cells are right-aligned (numbers,
dates); text columns such as log messages get `.cell-text` (left-aligned).
`.data-table-centered` centres every cell, as on the users page. An empty
cell shows an em dash (`&mdash;`), not nothing. Column widths
go in CSS per table (`.log-table th:nth-child(1)`), not in `style=`. Log
lines with a state get `.cache-line-error` / `.cache-line-success`. Never
build a table out of `div`s with fixed widths.

### 5.7 Badges

Small, inline, `0.25em` radius, `0.15em 0.5em` padding:

- Server name: `.tautulli-server-badge`, yellow with black text.
- State: `.user-active-true` (`--green`) / `.user-active-false` (`--red`),
  with a word ("Active" / "Inactive"), never a raw `true`/`false`.

### 5.8 Collapsible group and modal (admin)

- Customization groups (`.form_block`) collapse with
  `.form_hidden` (fully closed and out of the tab order) ↔ `.form_shown`, 1s
  transition, toggled by a `tweak.svg` "Custom text" button under them
  (`toggle_hidden_form`; build the button with `buttonHtml({..., type:
  "button", controls: "<group id>"})` so it carries `aria-expanded`). Other
  show/hide text, like the caching page's explanation, uses the `hidden`
  attribute with the same toggle. The group colour
  tells you the case: `.form_block-plural` (`--queenblue`, also the default),
  `.form_block-singular` (`--blue`), `.form_block-none` (`--cadetblue`).
- Modal (`.modal`): 40% black overlay, a solid `--charcoal` box (max 30em)
  with a yellow border, and a close cross at top right (a `<button
  class="close">` with `aria-label`). It starts `hidden`; an `h3` names what
  it shows, and lists inside it are a `.data-table`.

### 5.9 Top list (wrapped)

A `.status` panel with a `.status-title` and a `.stats-list` (scrolls past
75em). Each row is an `.item`: rank number left (`1.`), optional poster
thumbnail (60×90, 48×72 on mobile), then the details right-aligned with
the **title in bold**, then duration, then play count, one per line. The
top three rows of a **leaderboard of people** get medal backgrounds. Media
lists don't. Rows expand on hover to show clipped text; a normal row turns
`--charcoal`, a medal row keeps its colour (its text is black).

### 5.10 Poster and illustration

- In a fact panel the order is: sentence, then image, then a follow-up line.
  Use the poster (`.special-poster`, max 200×300) when the fact is about one
  title. Otherwise use an illustration.
- Illustrations (`web/assets/img/*.svg`) are flat scenes in the same style
  with blue figures and yellow/orange accents. In panels they are
  `.illustration` (15em, centred; `.illustration-spaced` adds 1em above and
  below); in the intro/outro `.illustration-full`. They are decorative:
  `alt=""`. A new
  illustration must match that style. Each one has a fixed meaning (e.g.
  `bored.svg` = nothing to show, `old-man.svg` = oldest item,
  `champion.svg` = completion, `awards.svg` = most played).

### 5.11 Loading

- The `loading.gif` spinner (`.spinner`) sits on a 4em white square with
  1.5em radius and 1em padding, centred.
- The wrapped page opens behind a full-screen `--charcoal` `#loading`
  overlay that fades out (2s) when the stats are ready.

### 5.12 Footer

On every page, under the main panel, a small centred box: panel fill,
0.12em yellow border, 0.5em radius, white 0.75em links without underline
(`.footer-link`):
`Wrapperr | Admin | GitHub (<version>)`. The wrapped page hides it while
the stats are shown.

### 5.13 Share link

At the end of the wrapped page and on the front page after sign-in, built by
`shareLinkHtml(prefix, deleteAction)` and shown with `showShareLink(prefix,
url)` (`functions.js`): the heading "Shareable link (valid for 7 days):", a
white bar with the URL (black 0.8em text, selectable) and icon buttons on
its right: copy (`share.svg`), open (`external-link.svg`), delete
(`trash.svg`, only where the user can delete it). The result of copying
shows in the box's form message.

### 5.14 Winter theme

`winter_theme` adds two layers of falling snowflakes (❅ ❆ ❄) and the blurred
`winter.webp` photo behind the front page. The blurred layer
(`#background_image`) is larger than the screen so its faded edge stays out
of view. It's the only decorative motion
in the app, and it's off on the wrapped page.

---

## 6. Words

- **Sentence case** for headings, buttons and labels: "Sign out",
  "Add Tautulli server", "Application name". Product names, acronyms and
  named features keep their capitals: Plex, Tautulli, Wrapperr, HTTPS, URL,
  "Plex Auth" (the documented sign-in mode), "HTTP Basic".
- Buttons name the action: "Save", "Log in", "Sync with Tautulli",
  "Test Tautulli connection". The result message uses the same verb ("Saved").
- Admin labels are short and end with a colon. The details go in `title`.
- Errors say what failed and what to do next, in plain words, without
  apologising.
- **Public-page wording is configuration.** Every user-facing string on the
  front page, wrapped page and share links lives in `wrapperr_customize`
  (`files/configDefault.json`) so admins can translate it. Never hard-code
  it in JS or HTML. There are two kinds:
  - **Wrapped content** (titles, sentences, units): read from `functions`
    in `get_stats.js`, with its own field on the customization page.
  - **Buttons and messages** ("Unwrap", "Sign out", share box, errors): the
    page-text keys. Use `pageText("wrapperr_...")` in JS, and
    `data-page-text="wrapperr_..."` (or `data-page-text-alt`) on static
    markup. The server sends them as `wrapperr_text` in the version reply.
    A new one needs: a field in `models.WrapperrCustomize` listed in
    `pageTextFields()`, a default in `configDefault.json` **and** in
    `pageTextDefaults` (`functions.js`; a test checks they match), and an
    entry in `pageTextFields` in `customization.js`. Empty values go back to
    the default, so no migration is needed.
  - Only the loading screen's "Loading..." and the error shown when the
    version reply itself fails stay in English, since the wording isn't
    known yet.
- The default voice is cheeky and friendly ("You're not watching the credits
  like a nerd, are you?"). Admin copy is plain and factual.

---

## 7. Feedback and dialogs

- Show results **in the page**: a form message (5.5) next to the form, a
  state colour on the button, or a line in the result table. If a page
  can't load at all, `showAdminPageError(text)` replaces the body with the
  error and a Reload button. Don't reload automatically: a failing request
  would loop.
- `confirm()` is allowed only before a destructive or disruptive action
  (delete a link, clear the cache, change the URL base).
- Don't add new `alert()` calls.

---

## 8. Motion

- Allowed: the section colour change (1s), the loading overlay fade (2s),
  the background photo (2s), opening collapsible groups (1s), list rows
  expanding on hover (1s), decade-bar hover highlight, the winter snow.
- New motion must respond to something the user did, show what changed,
  and stop under `@media (prefers-reduced-motion: reduce)`. No entrance
  animations on scroll.

---

## 9. Accessibility floor

Every UI change must meet these:

- Contrast as in 2.4.
- Every input has a `<label for>`. Icon-only controls have a `title` and an
  `alt`/`aria-label`. Decorative images get `alt=""`.
- Clickable things are `<button>` or `<a>`, not `<img>` or `<div>`, so they
  can be reached by keyboard.
- Keyboard focus is visible. Don't remove the outline without replacing it.
- No horizontal scroll at 390px.

---

## 10. How to build it

- Styles go in the surface's stylesheet as **classes**. Don't add new `style=`
  attributes in HTML or JS strings. The CSP still allows inline styles, but
  they can't be reused and they drift. The only exception is values computed
  at runtime (chart bar heights, a fill percentage).
- JS changes state by toggling classes (`classList`) instead of setting
  `element.style`, except to show or hide something. For show/hide in new
  code use the `hidden` property; both stylesheets make `[hidden]` win over
  any `display` rule. Never set `style.display` on an element that starts
  out `hidden`.
- Shared markup builders go in `web/js/functions.js` (both surfaces) or
  `adminFunctions.js` (admin only). Don't copy-paste markup. Existing ones:
  `assetUrl`, `buttonHtml`, `iconButtonHtml`, `showFormMessage`,
  `setButtonEnabled`, `shareLinkHtml`/`showShareLink`, `pageText`/
  `setPageText` (both surfaces);
  `adminPageHeaderHtml`, `adminFormMessageHtml`, `showAdminPageError`
  (admin).
- Untrusted text goes through `escapeHtml()` or `textContent`, and handlers
  use `data-action` (see `CONTRIBUTING.md`).

## 11. Checking your change

Use the Docker harness (`docker-test/README.md`):

```sh
cd docker-test
./up.sh                                   # rebuild after every web/ change
./ui.sh check                             # all pages; report.json must have 0 problems
./ui.sh page /admin/settings --admin --mobile --name settings-mobile
./ui.sh page / --mobile --no-full --name front-mobile
```

Look at the screenshots at desktop **and** mobile width before opening the
PR. The tiles are taken after scrolling to each position, so the wrapped
page's section colours show as a user sees them. `ui.sh` doesn't click; for
states behind an action (messages, share box, modal), check by hand or with
a throwaway Playwright script run in the `ui` container.
