# UI style conflicts

Places where the UI went against [`STYLE_GUIDE.md`](STYLE_GUIDE.md), and what
was done about them. Each entry names the guide section, where the problem
was, and the fix.

**Process:** when you fix an entry, keep it and mark it `✅ Solved` with a
short **Resolution** line saying what changed (code or guide). Whenever you
find a new deviation you aren't fixing, add an `⬜ Open` entry. If the right
fix is to change the guide instead of the code, do that and say so in the
resolution.

Found on 2026-12-06 by reading `web/` and running the Docker harness. Fixed
the same day. Checked with `./smoke.sh` (all pass), `./ui.sh check` (12
pages, 0 problems), mobile shots of `/`, `/admin/tautulli` and
`/admin/users`, and a Playwright click-through of the connection test, the
settings error, the users history modal, the empty-search error and the
share/copy flow (0 errors, 0 dialogs).

Severity: **bug** = broken or unreadable for users · **visual** = looks
inconsistent · **code** = looks fine but the implementation breaks a rule.

## Status

| # | Conflict | Status |
|---|---|---|
| C1 | Users table columns don't line up | ✅ Solved |
| C2 | Admin Return button overflows on mobile | ✅ Solved |
| C3 | White text on medal colours | ✅ Solved |
| C4 | Red error text on a dark panel | ✅ Solved |
| C5 | Return button uses the trash icon | ✅ Solved |
| C6 | Share-link icons differ between pages | ✅ Solved |
| C7 | Title Case in labels and buttons | ✅ Solved |
| C8 | Typo "Tautlli item length" | ✅ Solved |
| C9 | Unstyled links in admin | ✅ Solved |
| C10 | Test button uses `lightgrey` | ✅ Solved |
| C11 | Font fallback is `serif` | ✅ Solved |
| C12 | Radius and border widths vary within a surface | ✅ Solved |
| C13 | Inline `style=` everywhere | ✅ Solved |
| C14 | Copy-pasted button markup instead of builders | ✅ Solved |
| C15 | `alert()` for feedback | ✅ Solved |
| C16 | `<p2>` as a made-up element | ✅ Solved |
| C17 | `:root` blocks differ | ✅ Solved |
| C18 | Clickable images | ✅ Solved |
| C19 | No reduced-motion handling | ✅ Solved |
| C20 | Dead CSS | ✅ Solved |
| H1 | Wrapped tiles don't show section colours | ✅ Solved |
| C21 | Hard-coded wording on the public pages | ✅ Solved |
| C22 | Error messages that mention PHP | ✅ Solved |

---

## Bugs

### C1. Users table columns don't line up — ✅ Solved (bug, §5.6)
`/admin/users` at 1440px: each user row wrapped onto two lines, so the
badges, checkbox and buttons ended up under the wrong headers. Cause: fixed
`em` widths on `.user-*` cells added up to more than the panel width, and
`.user-details` wrapped.
**Resolution:** `users.js` builds a real `<table class="data-table
data-table-centered users-table">` in a `.table-scroll` box (scrolls
sideways on phones). The `.user-*` row classes are removed from
`admin.css`. The history/view buttons are `iconButtonHtml()` with titles.
Also: cancelling the "ignore user" confirm now puts the checkbox back.

### C2. Admin Return button overflows on mobile — ✅ Solved (bug, §4.4)
`/admin/tautulli` at 390px: the Return button ran past the right edge of the
panel.
**Resolution:** the cause was `.btn { max-width: 20em }` overriding
`.form-control { max-width: 100% }`. Removed it, and `.form-group` got
`max-width: 100%`. Checked at 390px on `/admin/tautulli`.

### C3. White text on medal colours — ✅ Solved (bug, §2.4)
The leaderboard's gold/silver/bronze rows kept white text (contrast
1.9 / 1.6 / 2.8).
**Resolution:** `.gold, .silver, .bronze` in `wrapped.css` set
`color: var(--black)` and drop the text shadow.

### C4. Red error text on a dark panel — ✅ Solved (bug, §2.4, §5.4)
The front page's `#results_error` was red text on the panel (about 1.9:1),
and the caching log coloured lines red/green on `--charcoal`.
**Resolution:** a new **form message** component (`.form-message` in both
stylesheets, guide §5.5): white box, black text, red or green left bar,
hidden while empty, set by `showFormMessage()`. It's used for every
result/error line. Caching log lines use `.cache-line-error` /
`.cache-line-success` (white cell, black text, coloured left bar).

## Visual inconsistencies

### C5. Return button uses the trash icon — ✅ Solved (visual, §5.3)
Every admin sub-page's "Return" used `trash.svg`.
**Resolution:** `adminPageHeaderHtml()` (`adminFunctions.js`) builds the
Return button + rule for every sub-page with `restart.svg`. The admin
settings sub-view in `admin.js` uses `restart.svg` too.

### C6. Share-link icons differ between pages — ✅ Solved (visual, §5.3, §5.13)
The front page and the end of the wrapped page each had their own share box
with different icons and headings.
**Resolution:** `shareLinkHtml(prefix, deleteAction)` / `showShareLink()`
in `functions.js` build one box for both: heading "Shareable link (valid for
7 days):", copy (`share.svg`), open (`external-link.svg`), delete
(`trash.svg` where allowed). The shared actions `copy_share_link` /
`open_share_link` replace `copy_link_user` / `open_link_user`. Copy falls
back to selecting the link on plain-HTTP servers, where
`navigator.clipboard` doesn't exist (it used to throw there), and reports the
result in the box. (Making the heading configurable is part of C21.)

### C7. Title Case in labels and buttons — ✅ Solved (visual, §6)
**Resolution:** changed to sentence case: "Admin login", "Sign out" (front
page and admin), "View as user", "Application name", "Wrapperr URL base",
"Tautulli URL base", "Tautulli server name", "Enable posters", "Poster cache
age (days)", "Library IDs to use". "Use Basic Auth" became "Use HTTP Basic
auth". **Guide changed:** §6 now says acronyms and named features keep
their capitals, so "Use HTTPS" and "Use Plex Auth" (the documented
sign-in mode) stay as they are.

### C8. Typo "Tautlli item length" — ✅ Solved (visual, §6)
**Resolution:** "Tautulli item length:" in `tautulli.js`.

### C9. Unstyled links in admin — ✅ Solved (visual, §2.2)
**Resolution:** `a { color: inherit; text-decoration: underline }` in
`admin.css`, and the inline style on the customization "Read more here" link
is removed.

### C10. Test button uses `lightgrey` — ✅ Solved (visual + code, §2.1, §5.2)
**Resolution:** new token `--grey: #d3d3d3` in both `:root` blocks. The test
button toggles `.btn-neutral` / `.btn-success` / `.btn-failure`
(`setTestResult()` in `tautulli.js`) and shows the reason in a form message
under it ("Connected to Tautulli." / what to check). No more
`style.backgroundColor`, and no `alert()`.

### C11. Font fallback is `serif` — ✅ Solved (visual, §3)
**Resolution:** `'Roboto', sans-serif` everywhere in both stylesheets.
Bundling Roboto under `web/assets/` instead of loading it from Google Fonts
is still a possible later step. It's not a guide rule, so it isn't tracked
here.

### C12. Radius and border widths vary within a surface — ✅ Solved (visual, §4.3)
**Resolution:** reduced to two radii per surface. Wrapped: `0.5em`. Admin:
`0.5em` for containers (main panel, footer and customization groups moved
from `6px`) and `0.25em` for controls. The spinner square went from 25px to
`1.5em` (the same size). Guide §4.3 lists the set.

## Code that broke the rules

### C13. Inline `style=` everywhere — ✅ Solved (code, §10)
**Resolution:** all static inline styles are replaced with classes:
`.section`, `.section-bookend`, `.bookend-text`, `.section-actions`,
`.boks2-flush`, `.fact-panel`, `.illustration(-spaced|-full|-bored)`,
`.btn-compact`, `.stat-emphasis`, `.decade-chart*` + `.tooltip-*`,
`.footer-link`, `.spinner`, `.front-column*`, `.front-gift`, `.share-link*`,
`.textarea-tall`, `.table-scroll`, `.data-table`, `.form_block-*`,
`.btn-needs-setup`, `.mfa-qr`, `.mfa-secret`. The duplicate `id='list3'`
on every fact panel is gone, and so is the duplicate `id="singular"` /
`"plural"` on customization groups. The only `style=` left is each decade
bar's data-driven height and colour, which §10 allows. Manual
`style.opacity` toggling is replaced by `.btn:disabled`. The tooltip uses
`.tooltip-visible`. Elements that start hidden use the `hidden` attribute,
backed by `[hidden] { display: none !important }`.

### C14. Copy-pasted button markup instead of builders — ✅ Solved (code, §10)
**Resolution:** `buttonHtml()` and `iconButtonHtml()` in `functions.js`.
All about 50 hand-written buttons in the JS are converted (labels escaped,
icons via `assetUrl()`). On the way, two duplicate IDs were fixed
(`log_menu` on the Users button, `get_user_show_stats_custom_button` on
"Custom language"), plus one on the front page, where the search
button's wrapper `div` had the same `id` as the button, so the button was
never actually disabled. The three static buttons in `frontpage.html` use
the same markup.

### C15. `alert()` for feedback — ✅ Solved (code, §7)
**Resolution:** 0 `alert()` calls left in `web/`. Validation and API errors
go to the page's form message (`settings_message`, `tautulli_message`,
`customization_message`, `cache_message`, `log_message`, `users_message`,
`password_form_error`, `mfa_error`, `results_error`, share-link messages).
A failed config load now shows `showAdminPageError()` with a Reload button
instead of `alert()` + an automatic reload (which could loop). `confirm()`
stays only for the destructive cases in §7. Also: cancelling the URL-base
confirm on the settings page re-enables the Save button.

### C16. `<p2>` as a made-up element — ✅ Solved (code, §5.2)
**Resolution:** button labels are `<span class="btn-label">`, and the five
non-button uses in `admin.js` are `<span class="form-note">`. The `p2` CSS
rules are removed. Guide §3/§5.2 updated.

### C17. `:root` blocks differ — ✅ Solved (code, §2.1)
**Resolution:** both blocks now have the same tokens (`--lightblue` added to
`wrapped.css`, `--grey` added to both, stray `;;` removed).

### C18. Clickable images — ✅ Solved (code, §9)
**Resolution:** the front-page gift is an `<a class="front-gift"
aria-label="Wrapperr home">`. The share-box actions are `<button>`s from
`iconButtonHtml()` with `title` + `aria-label`. The users-modal close is a
`<button class="close" aria-label="Close">`. Decorative images have
`alt=""`.

### C19. No reduced-motion handling — ✅ Solved (code, §8)
**Resolution:** `@media (prefers-reduced-motion: reduce)` in both
stylesheets sets transitions and animations to 0s. `wrapped.css` also
hides the snow.

### C20. Dead CSS — ✅ Solved (code, §10)
**Resolution:** removed `.form_button`, `.form_input`, `.tekst`,
`.status_tekst`, `.boks-knapp`, `.load_top_10`, `.tittel`, `.info`,
`.info_name`, `.item-expandable`, `.button`, `.server`, `.list`, `.you`,
`.sign_out`, the old `#share_wrapped_*` rules, `.user-*` row rules, the
empty `p {}` and the duplicate `label` rule. Removed the stale
`<!-- Bootstrap 4 CSS -->` comments from every HTML page. Each class was
checked with `grep` before removal, and the pages compared in screenshots.

## Harness gaps

### H1. Wrapped tiles don't show section colours — ✅ Solved
**Resolution:** `docker-test/ui/ui.js` scrolls to each tile and waits for
the 1s background transition before taking a viewport screenshot, so the
tiles show the section colours (verified: movies tiles orangered,
server-wide pistach, outro charcoal). `docker-test/README.md` updated.

## Found while fixing the above

### C21. Hard-coded wording on the public pages — ✅ Solved (code, §6)
"Sign in using Plex", "Loading...", "Unwrap", "Sign out", "Share wrapped
page", "Return", the share box (heading, button hints, copy messages, delete
question) and the front-page errors were hard-coded in `frontpage.html`,
`index.js`, `get_stats.js` and `functions.js`, so admins couldn't translate
them.
**Resolution:** 18 new `wrapperr_customize` keys (`wrapperr_plex_sign_in`
... `wrapperr_share_link_copy_failed`) in `models.WrapperrCustomize` and
`configDefault.json`. Existing configs get them filled on load
(`FillEmptyPageText`, called from `VerifyNonEmptyCustomValues`), and saving
an emptied field puts the default back right away (`routes/admin.go`), so no
migration was needed. The version reply carries them as `wrapperr_text`;
`pageText()` / `setPageText()` in `functions.js` apply them (static labels
via `data-page-text`). The customization page has a new "Custom page text"
group. While doing this, the error wording was rewritten per §6
("Wrapperr is not configured." → "Wrapperr is not set up yet. Ask the
server admin to finish the setup."; "API response can't be parsed." → "The
server's reply could not be read. Try again in a moment."), and the delete
question became "Delete this link? It stops working for everyone you shared
it with." Tests: `files/page_text_test.go` (every key has a default; custom
values kept; old configs filled; the JS defaults match
`configDefault.json`). Checked in the harness: changed text shows on the
front page, wrapped page, share box and share-link page; an emptied field
falls back; HTML typed into a field shows as text. Guide §6 updated with the
recipe for new keys. Still in English: the loading screen and the error
shown when the version reply itself fails, since no wording is known at
that point. The admin-only "view as user" errors in `frontpage.js` also
stay in English, since admin copy isn't translated.

### C22. Error messages that mention PHP — ✅ Solved (visual, §6)
`get_stats.js` and `caching.js` checked replies for PHP's "Maximum execution
time of" and showed a PHP-specific message. Wrapperr is Go, so that branch
never ran.
**Resolution:** removed both branches. The wrapped page shows the
`wrapperr_api_error` text; the caching page says "The server's reply could
not be read. Try again, or cache fewer days at a time."
