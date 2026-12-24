# Changelog

## 1.62.61 — 2026-12-24

- New **database dictionary**: friendly names for the tables, views and columns of each saved connection,
  only shown (queries and every operation keep the real names; the database is never changed).
  - **Use Dictionary** switch, saved per connection, in the connection's settings and the Dictionary tab.
    When it's on, the object list, the tab title and the Data grid's column headers show the friendly
    names. A missing name shows the real one.
  - New **Dictionary** tab: every table and its columns, real beside friendly names, edited in place and
    saved; search, *only named*, **Generate** (every table and column of the database, the names given
    kept), **Import…** and **Export**.
  - Import checks the file against the database. It reports invalid JSON, missing fields, wrong types,
    duplicates and unknown tables or columns (with "did you mean" for a case mismatch) by their place
    in the file, and changes nothing when there are errors. Unknown entries can be left out on request.
  - Export writes every table and column (generated from the database when there is no dictionary
    yet), to edit and import again. The user name and password are only included when you tick *with
    user name and password*. Import never uses a file's connection settings.
  - **Import Dictionary** and **Export Dictionary** in the connection's settings too.
  - Kept in `cactus.conn.db`, encrypted with the connection's password (resealed when it changes,
    deleted with the connection).
  - API: `GET/PUT/DELETE /api/dictionary`, `PATCH /api/dictionary/entry`, `POST /api/dictionary/generate`,
    `/validate`, `/import`, `GET /api/dictionary/export`, `PUT /api/dictionary/use`, and `useDict` on
    saved connections.

## 1.62.60 — 2026-12-24

- New **☰ → Query backups**: back up and restore the saved queries of the Advanced query builder.
  - One card per project (with the databases it links): **Back up now**, a **schedule** (off, every
    hour at a minute, every day at a time, or every week on a day at a time, in the server's time
    zone) and how many scheduled backups to keep.
  - A scheduled backup is only written when a query changed; *Next* and the last run (or its error)
    show on the card.
  - Each backup can be downloaded, restored or deleted; **Upload…** adds a downloaded backup file.
  - Backups are JSON files in `export/projects/<project>/query-backups/`, with every query and
    version still sealed with the project's key: nobody can read them from the file, and scheduled
    backups need no password.
  - **Restore…** needs the project open (it offers to open it) and shows each query as missing,
    changed or the same. A changed query gets the backup's text as a new version (its history
    stays), a missing one is added back with its versions, and the project's other queries can be
    deleted too. The project's queries are backed up first (*before restore*), so a restore can be
    undone.
  - New `/api/querybackups` routes. Deleting a project deletes its schedule.

## 1.62.59 — 2026-12-24

- Compare databases: **⇄ Make master**, next to *Database*, makes the chosen database the master.
  - The old master takes its place among the compared databases.
  - The comparison and every script are made again the other way round, from the definitions
    already read: a moment, where reading the databases took minutes. **Script** then brings the
    old master to the new master's structure.
  - The *Drop what the master doesn't have* switch applies as set now.
  - The Master and Compare with choices follow the swap.
  - New `POST /api/compare/{job}/master`. A comparison's definitions are kept for an hour, with
    its result.
- Compare databases: **Export PDF** downloads the comparison as one page.
  - It shows the master, each database's counts, and the listed objects (as filtered) with
    their status in every database and what differs in tables.
  - The page is A4 or larger, taller or wider where needed.
  - It is a text PDF (searchable, sharp at any zoom), written in the page without a library.

## 1.62.58 — 2026-12-24

- **Container guide:** [docs/CONTAINER.md](docs/CONTAINER.md) has step-by-step commands for Docker
  Desktop, Docker CE (on the server, or from Windows/macOS over SSH), k3s (on Linux, or in a
  Multipass VM on Windows/macOS) and Kubernetes, from Windows, macOS and Linux. Each platform
  has its own update steps, because a container can't update itself. The README links it.
- `deploy/release.Dockerfile`: builds the image straight from a GitHub release, with no copy of
  the repository needed: `docker build -t cactusdb <its raw GitHub address>`. It takes
  `CACTUSDB_VERSION`, latest or a version number, and checks the program against the release's
  `SHA256SUMS`. It builds for another processor without emulation.
- `deploy/kubernetes.yaml`: one `kubectl apply` for k3s or Kubernetes, with no image to build or
  push.
  - The pod's init container downloads the release's program for the node and checks it.
  - Updating is `kubectl rollout restart`, or `set env CACTUSDB_VERSION=<version>` to pin one.
  - Two PersistentVolumeClaims keep the data.
  - It runs as a non-root user with a read-only root filesystem.
- Check for update:
  - A **Container guide** button, and a line for cactusdbs run in Docker or Kubernetes.
  - In a container, a notice replaces *Install*: it explains why the container can't update
    itself and links the guide.
  - `/api/update` gives `containerGuide` and `container`.

## 1.62.57 — 2026-12-09

- Source layout: the Go code no longer sits in the repository's top folder.
  - `cmd/cactusdb/`: the command (`go build ./cmd/cactusdb`).
  - `internal/app/`: the application.
  - `internal/logrotate/`, `internal/release/`, `internal/termlog/`: daily log files,
    release signing, and the non-blocking terminal log, as packages of their own.
  - `web/embed.go`: builds the page into the binary.
- `scripts/build.sh`, the CI workflows and `deploy/` build `./cmd/cactusdb`; the deploy
  scripts read the version from `VERSION`. Nothing changes for running or installed
  cactusdbs: the release files, `VERSION`, `setup.sh` and `setup.ps1` keep their names
  and places.

## 1.62.56 — 2026-12-09

- Advanced query builder: opening or saving a query loads only its list of versions
  (number, date, name, description) for the version menu; a version's SQL is fetched when
  it is picked. Before, every version's full SQL came with each open and save.
- Why: on 10.66.1.136's network, the connection from the browser to cactusdb's port was
  cut for about 5 minutes right after such an answer (query 590's eight versions, written
  with `char(10)`), so the next Run never reached cactusdb, which kept running; port 22 of
  the same server stayed reachable meanwhile.

## 1.62.55 — 2026-12-08

- Advanced query builder: while a query runs, the progress the page asks for every 300 ms
  no longer repeats the query's SQL (the page has it); nor does the result.
- Concatenate: a new line or tab between the parts is written in the SQL as itself, in
  quotes (`'` new line `'`), instead of `char(10)` / `char(9)`. SQL written by 1.62.50–1.62.54
  is still read; CONCAT (n) → OK writes it the new way.
- Why: on one network, a firewall that inspects traffic cut the browser off from cactusdb
  for 5 minutes each time an answer carried SQL full of `char(10)` (a query's versions, a
  run's progress): the run seemed stuck and Cancel seemed not to work, though cactusdb had
  answered. If it still happens, ask the network's administrator to allow cactusdb's
  traffic.

## 1.62.54 — 2026-12-07

- Advanced query builder, speed: a filter with a whole number on a text column
  (`opt_conserva.cons_tag = 590` on a `char(3)` column, as a value typed in the grid is
  written) is sent to the table's database as `'590'`, as SQLite compares it, instead
  of reading the whole table (a query on a large table didn't get its first row in
  minutes); `IN (34, 43)` on a text column likewise.
- Advanced query builder: running a query again while the one before it is still reading
  no longer waits for that read to stop: the project (and the page) kept waiting on a
  database slow to give up the read, until the browser gave up after about 45 s and
  the server seemed not to answer.
- Concatenate: each part's own separator has a *Special…* list too (new line, tab,
  comma…, or *the default separator*).
- Every table and grid: drag the right edge of a column's header to make it wider or
  narrower (kept for that table, double-click the edge for the table's own widths);
  select rows (click a data grid's row, Ctrl/⌘-click to add one, Shift-click a range)
  and copy them as comma separated values or as JSON from the bar that shows, or with
  Ctrl/⌘+C.

## 1.62.53 — 2026-12-07

- Advanced query builder, Concatenate: each column part can have functions applied in
  order before it is joined (TRIM, then camelCase: `cdb_camel(TRIM(o.name))`); each part
  can have a separator of its own in front of it, and a part without one gets the default
  separator; a new part starts empty, so its column (or *text of your own*) is chosen from
  the list; parts can be dragged into place by their ⠿. The SQL is
  `cdb_join(part, separator, part, …)`, a new function that leaves a NULL or empty value
  out with the separator in front of it. Concatenations written by earlier versions still
  open in the form.

## 1.62.52 — 2026-12-07

- Advanced query builder, Concatenate: the separator goes only between columns that have a
  value; a NULL or empty one is left out with its separator ("In need of work, Rebind"
  rather than "In need of work, , , , Rebind"). A concatenated column saved before: click
  its CONCAT (n), then OK, to write it this way.

## 1.62.51 — 2026-12-07

- Advanced query builder, speed: an `IN` list in the WHERE (`o.coded_tag IN ('034', '043')`;
  text values on a text column, whole numbers on a number column) is sent to the table's
  database, so only those rows are read instead of the whole table (a query on a large
  production table could take minutes).
- Advanced query builder, progress: the rows read so far are shown every quarter second; the
  card names the table being read and whether only some of its rows or the whole table is
  read, and says when the database hasn't sent a row yet.

## 1.62.50 — 2026-12-07

- Advanced query builder, Concatenate: special characters between the parts or in a text
  part: a new line (`\n`), a tab (`\t`), picked in a *Special…* list (new line, comma and
  new line, empty line, tab, space, comma, dash, bar, semicolon) or typed; written as
  `char(10)`, `char(9)` in the SQL and read back when the column is changed. The result grid
  shows a value's new lines as lines.

## 1.62.49 — 2026-12-07

- Advanced query builder: **Concatenate** as a calculated column (*Add column… → ＋
  Concatenated column*, or CONCAT in the Calculated column form): columns and text joined in
  the order given, with what goes between the parts; a column without a value (NULL) counts
  as empty text (''). It shows as *CONCAT (n)* in the grid; a click changes it.
- Advanced query builder: a **search box** above the project's queries in the left panel
  (name and description; Enter opens the first match, Esc clears).

## 1.62.48 — 2026-11-27

- Advanced query builder: the query's **Save** turns green while the query has changes to
  save (the project's too, while the project or the query has); the project's Save saves
  the project and the query in the editor.
- Advanced query builder, exports: every row of the query (the grid's *Show* doesn't limit
  them); a query with a `LIMIT` of its own gets `.limited-export` in the file's name. Files
  are named after the query in CamelCase words joined by dots
  (`034, 043 - Coded name` → `034.043.Coded.Name_….csv`).
- Advanced query builder, *Column definitions*: ↑ and × are the first column of each row.
- Advanced query builder, *Calculated column*: **First apply to the column**: functions on
  the column before the CASE or function works on it, e.g. `CASE LENGTH(o.rep_a) WHEN 7 …`.

## 1.62.47 — 2026-11-27

- Advanced query builder, exports: the column names in the files have no spaces and are
  lowercase, in every format (*Name in the output* `This Is A Col` → `thisisacol` as the
  Excel or CSV heading, JSON key and XML name); the grid and the query keep the name as
  written. Two names that become the same are kept apart (`ab`, `ab_2`).
- Advanced query builder, left panel: the list of project tables scrolls on its own in the
  panel's height, like the list of queries.

## 1.62.46 — 2026-11-27

- Advanced query builder, *Column definitions*: columns are resized by dragging the edge of
  their heading (double-click: the default width), remembered in the browser; *Name in the
  output*, the lists and the filter boxes fill their column; an empty filter list reads
  *operator…*, its box *value*; the row with *Add column…*, *All columns*, *Distinct rows*
  and *Limit* is aligned.
- Advanced query builder, left panel: a **New query** button beside *Project queries*, and
  the list of queries is resized by dragging the line under it (remembered).
- Advanced query builder: the fold buttons (Query, SQL, Diagram, Column definitions,
  Results and export, Project queries, Project tables) are bold with a solid arrow, like
  *Databases and tables*.

## 1.62.45 — 2026-11-27

- Advanced query builder: the open project's bar keeps only Save, the *Export all queries*
  icons and Close. Project password (🔑), duplicate and delete are in each row of the
  projects list (the password button is new there).
- Advanced query builder: the *Project queries* and *Project tables* headings in the left
  panel fold their list away and open it again; the browser remembers which are folded.

## 1.62.44 — 2026-11-26

- Advanced query builder: **Export all queries** runs the queries several at once, one per CPU
  core and at least 5, each on a staging copy of its own, so a long query doesn't hold up the
  others. The form shows how many run at once, each query's time, and the total; a query that
  fails doesn't stop the others; Cancel stops them all. The query in the editor and its result
  in the grid are left as they are.

## 1.62.43 — 2026-11-26

- Advanced query builder: the projects list has the **Export all queries** icons (Excel, CSV,
  JSON, XML, all four) in each row, as a group of their own right after *Open*.
- Advanced query builder: while a project is open, the left panel lists **Project queries**
  (that project's saved queries) above its tables; a click opens one in the editor.
- Exported files: a CSV preview has a **Raw Data View** checkbox before *Download*: ticked, the
  file's text is shown as written in a text box instead of a table.

## 1.62.42 — 2026-11-26

- Advanced query builder: in the CASE form (and the Calculated column form) *then show* and
  *Otherwise* take a value of your own or another column's value, picked in a list beside the
  box or found by typing; no table and column name to type. A column shows in green; other
  text, even with a dot (`Mr.Smith`), is quoted.

## 1.62.41 — 2026-11-26

- Advanced query builder: the **Calculated column** form has **Totals**: *Number of rows*
  (`COUNT(*)`), and COUNT, SUM, AVG, MIN, MAX of a column. The columns ticked Group become
  `GROUP BY`, so it counts the items per group (one row per group).

## 1.62.40 — 2026-11-26

- Advanced query builder: **Export all queries** icons in the project's bar, before Delete
  (Excel, CSV, JSON, XML, all four): every saved query runs at its latest version and all its
  rows are exported, one file per query and format, with each query's progress, rows and
  downloads (or its error) in a form, and Cancel.

## 1.62.39 — 2026-11-26

- Speed: answers are gzip-compressed for the browser. The page, scripts and styles (about
  1.2 MB) arrive as about 260 KB; query results shrink about five times (50,000 rows: 2.3 MB
  sent as 420 KB), so data shows sooner over a network. Compressed downloads (.zip, .xlsx) and
  small answers are sent as they are. The page and its files carry an ETag: an unchanged page
  reloads with a 304 and nothing downloaded; after an upgrade the new page loads at once.

## 1.62.38 — 2026-11-26

- Advanced query builder: **Add column… → Calculated column**: a form takes the name in the
  output, the function (CASE, or any function or format of the **ƒ** list) and the column it
  works on, and for CASE its values, and adds it as a row of *Column definitions*. The form of
  the **CASE** column can move a CASE to another column.

## 1.62.37 — 2026-11-26

- Advanced query builder: *Column definitions* has a **CASE** column: its button builds a
  CASE for the row in the form (no SQL to type), *CASE (2)* changes it and × removes it.
  A CASE typed in the SQL box shows there too.

## 1.62.36 — 2026-11-26

- Advanced query builder: the CASE form shows the values the column holds in the last result
  and offers them as you type; **Add every value** gives each its row, and OK warns when none
  of the CASE's values is in the column (a CASE on the wrong column shows only *Otherwise*).

## 1.62.35 — 2026-11-26

- Advanced query builder: **CASE** (*if the value is … then …*) in a column's **ƒ** list:
  a form takes each value and what it becomes, and what any other value shows (NULL when
  empty), e.g. `CASE o.coded_tag WHEN '034' THEN 'Scale' WHEN '043' THEN 'Area code' ELSE
  NULL END`. It is changed by a click on it in the grid, works on filters too, and a CASE
  typed in the SQL box shows in the grid.

## 1.62.34 — 2026-11-26

- Advanced query builder: a **Refresh** icon button in the query bar reads the project's
  saved queries again, adding those saved since in another window or by someone else; the
  query in the editor stays as it is (one deleted elsewhere stays as a new query).

## 1.62.33 — 2026-11-26

- Advanced query builder: a **Rename** icon button in the query bar (beside Save as)
  renames the saved query, and can change its description, at once: it is saved as a new
  version of the query as last saved, and changes in the editor are kept, still to be saved.
- Advanced query builder: a filter's value goes into the SQL as you type it, so the SQL box,
  **Run** (also Ctrl+Enter in *Column definitions*) and **Save** always use the filters the
  grid shows; an edit still in a box of the grid is taken before a run or a save.

## 1.62.32 — 2026-11-26

- Advanced query builder: a filter no longer disappears when you move away from it. A
  value typed without an operator gets `=` (or `LIKE` when it holds `%`) instead of being
  dropped, and an operator chosen before its value is kept, with an orange border on the
  value box, while other columns are changed.

## 1.62.31 — 2026-11-17

- Advanced query builder: *Column definitions* scrolls to the right inside its own box
  (the page stays as wide as the window), with the column's name and type frozen on the
  left so they stay in view.

## 1.62.30 — 2026-11-17

- Advanced query builder: the card of a running query (with Cancel) is in the middle of the
  screen over the dimmed page, wherever the page is scrolled; it was over the results area.

## 1.62.29 — 2026-11-17

- Advanced query builder: every column shows its type after its name, in the diagram's
  tables and in *Column definitions* (`brn_no : varchar(100)`).

## 1.62.28 — 2026-11-17

- README, *Deploying to Docker, k3s or Kubernetes*: where the container's program comes from
  (download the Linux program of the newest release into `release/`, or `--from-source`),
  as a fresh copy of the repository has none. No change to the program.

## 1.62.27 — 2026-11-16

- Sign-in page: the install guide goes step by step for every container platform (Docker
  Desktop, Docker CE on a Linux server, Podman, k3s, Kubernetes) and every system the steps
  run on (Linux, Windows in Ubuntu on WSL 2, macOS): what to install first (Docker, git,
  Podman, k3s, kubectl, an SSH key), the settings, installing, opening it, and upgrading,
  status and removing it later. *Upgrade* goes by how cactusdb was installed and the
  system, with a particular version too.

## 1.62.26 — 2026-11-16

- Sign-in page (`--remotelogin`): **Install or upgrade cactusdb on your own computer or
  server**, in three tabs with a copy button for every command: *Standalone* (setup
  scripts, a download per system, starting it), *Container* (step by step with
  `deploy/deploy.sh` on Docker Desktop, Docker CE, Podman, k3s or Kubernetes, from Linux,
  macOS or Windows) and *Upgrade* (from the page, by hand, or a container).

## 1.62.25 — 2026-11-16

- README: *Save query* on the Data tab is the 💾 icon beside ▶ and ⟳ (it has been an icon
  since 1.62.13). No change to the program.

## 1.62.24 — 2026-11-16

- Advanced query builder: while a query runs, the results area is dimmed under a card
  with an animation, what is happening (tables read and rows so far, then the query
  running), a bar, the time since it started and a **Cancel** button.

## 1.62.23 — 2026-11-16

- README: *Security* says what a project password opens; *Files cactusdb creates* shows
  the projects in `cactus.conn.db` and their exports in `export/projects/<project>/`.
  No change to the program.

## 1.62.22 — 2026-11-16

- Advanced query builder: *Expand all* and *Collapse all* of grouped rows are icon buttons.

## 1.62.21 — 2026-11-16

- Advanced query builder: **Group** without a total groups the rows for reading, like a
  pivot table: a row per value (with its number of rows and the sums of number columns)
  that opens and closes on a click, *Expand all* / *Collapse all*, groups within groups for
  a second column. The exports keep the groups: Excel as an outline (collapsible in
  Excel), JSON and XML nested, CSV sorted by the groups. With a total, Group is still
  `GROUP BY` (a row per group). The grouping is kept in the SQL as a last comment line,
  `-- group rows by: ["Location"]`.

## 1.62.20 — 2026-11-16

- README: the advanced query builder in the introduction, and the menu table lists every
  item of the ☰ menu (E-mail server, Users, Advanced query builder). No change to the
  program.

## 1.62.19 — 2026-11-16

- Advanced query builder: the open project's name in the tab row has a **×** that closes the
  project (asking first about changes not saved), like ✕ in its bar.

## 1.62.18 — 2026-11-16

- With `--remotelogin`, **Sign out** is always at the bottom of the sidebar (under
  Connections) and an icon in the top bar, left of Events.
- Top bar: Refresh, Dashboard and Disconnect are icon buttons, and a **New connection** (+)
  button is added.
- Data tab: **All rows** (up to 1,000,000) in *Show*; the tables of the query are under the
  query; **Query**, **Tables of the query** and **Output** fold from their headings
  (remembered), and the query and its tables resize from their corner. "1 column", not
  "1 columns".
- Advanced query builder: *Column definitions* resizes from its corner (it starts as tall
  as its rows, up to 230 pixels).

## 1.62.17 — 2026-11-16

- The repository's folders are tidied: `scripts/` holds `build.sh` and `release.sh` (they
  work from any folder), `deploy/` holds `deploy.sh`, `deploy-container.sh`, the
  `Dockerfile` and `.env.example` (`deploy.sh` still reads a `.env` at the top), and
  `docs/` holds `GOOGLE_ANALYTICS.md`. What installed cactusdbs read from GitHub by name
  stays where it was: `VERSION`, `setup.sh`, `setup.ps1`, `release/SHA256SUMS`. The README
  has a *Folder layout* table. No change to the program.

## 1.62.16 — 2026-11-16

- README: updating a server by hand (copy the binary, check it against `SHA256SUMS`, swap
  it in and restart with the same options), for servers without internet or before 1.61.
  No change to the program.

## 1.62.15 — 2026-11-16

- Advanced query builder: a **project password** (🔑 in an open project) opens the project
  and connects every database it links without their own passwords: it keeps them,
  sealed with a key derived from it (Argon2id) and the store's key. A connection linked
  later or whose password changed is asked for once, then kept. Removable; projects
  without one open as before.
- Advanced query builder: **New project** is an icon button (+) that asks the name and the
  description in a form; in the projects grid, edit, duplicate and delete sit next to Open.

## 1.62.14 — 2026-11-16

- Advanced query builder: a ready-made format (`£#,##0.00`, `yyyy-MMM-dd`…) is shown
  before it is applied, to be changed into your own (`Zl #,##0.00`, `#,##0.00 zł`); a click
  on a chain ending with a format changes it again.

## 1.62.13 — 2026-11-15

- The tabs look more modern: plain text, a soft background on hover and an accent bar
  under the open one.
- Data tab: the grid shows its rows a page at a time, with a pager above and under it
  (rows per page 100 … 30000 or All, first/previous/next/last, a page number), as the
  advanced query builder's, which now has one under its grid too.
- Data tab: a **Refresh** button beside Run runs the query of the result again; Run, Refresh
  and Save query are icon buttons, and the export buttons are the coloured file icons.
- Advanced query builder: the projects are a grid: Open first, the name, the databases
  linked, the number of saved queries, created and changed, and edit, duplicate and delete
  buttons; the open project's Save, Duplicate, Delete and Close are icon buttons.

## 1.62.12 — 2026-11-15

- Advanced query builder: functions **Title Case** (Each Word Capitalised) and
  **camelCase** (wordsJoinedLikeThis).
- Advanced query builder: **formats** for a column's value: numbers (1,234.50, 1 234,50,
  percent), currencies (R, $, €, £) and dates, or a format of your own — a date
  (`yyyy-MMM-dd HH:mm`, `dddd d MMMM yyyy`) or a number (`#,##0.00`, `R #,##0.00`,
  `#.##0,00`). They are cactusdb's own SQLite functions (`cdb_title`, `cdb_camel`,
  `cdb_date`, `cdb_number`), usable in the SQL too.
- The **Download** button after an export is an icon; in the advanced query builder it
  comes first on each line, before the row count.
- README, Troubleshooting: a floating *Not Connected* label on every page is a browser
  extension's, not cactusdb's, and how to find which one.

## 1.62.11 — 2026-11-15

- Advanced query builder: **Search tables** lists the matching tables under it as you type;
  ↑ ↓ and Enter, or a click, adds one.
- Advanced query builder: drag a row of *Column definitions* by its grip (⋮⋮) up or down
  to change the order of the columns.
- Advanced query builder: *Column definitions* was squeezed to nothing when the SQL and the
  diagram were both open in a short window; the page now scrolls instead.

## 1.62.10 — 2026-11-15

- Advanced query builder: functions on a column go one around the other (TRIM, then
  LOWER: `LOWER(TRIM(c.name))`); × takes off the last one.
- Advanced query builder: each filter has its own functions on the column it compares
  (`UPPER(c.name) LIKE '%ES'`), and its value can be a function call
  (`lower(trim('aaa   '))`).
- Advanced query builder: more filters: **IN** / **NOT IN** (a list typed as `1, 2, 3`),
  GLOB / NOT GLOB, and IS / IS NOT (NULL equal to NULL).

## 1.62.9 — 2026-11-15

- Advanced query builder: a filter value typed plainly is quoted for you — `%ES` for LIKE
  gave "near "%": syntax error"; now it is `LIKE '%ES'`. Numbers, NULL, columns and
  function calls stay as typed.
- Advanced query builder: **BETWEEN** and **NOT BETWEEN** filters, with a from and a to box.
- Advanced query builder: a **Function** column in *Column definitions* runs a function on
  the value shown: UPPER, LOWER, TRIM, LENGTH, ROUND, ABS, CAST, NULL as empty or 0, and
  date formats (yyyy-mm-dd, dd/mm/yyyy, yyyy-Mon-dd, dd Mon yyyy, with the time, …). The
  SQL and the grid stay in step both ways.

## 1.62.8 — 2026-11-15

- Advanced query builder: the query bar's buttons are icons — **New query**, Save, Save
  as, Delete and Run (▶). *Execute* is gone: Run runs the query.
- Advanced query builder: **New query** and **Save as** ask for the name and description
  in a form; under the bar they show as text, and the pencil changes them.

## 1.62.7 — 2026-11-15

- **Check for update** is a button at the top right (a cloud with an arrow, first of the
  buttons there), with a dot when a newer cactusdb is out; it left the ☰ menu.
- Advanced query builder: **Search tables** beside *Add table* narrows its list to the
  matching tables; Enter adds the first.
- Advanced query builder: the results grid has pages: **Rows per page** 100, 200, 400,
  800, 1000, 10000, 30000 or All, first/previous/next/last and a page number; the
  browser remembers the size.

## 1.62.6 — 2026-11-15

- Advanced query builder: the SQL is above the diagram (it was beside it); **SQL** and
  **Diagram** each fold from their heading and are as tall as dragged.
- Advanced query builder: *Read in … · n tables* after a run folds the rows read per
  table; the line with the rows the query returned stays.
- Advanced query builder: a new link (dragging a column, *Link tables*, a suggestion or a
  foreign key) is a `LEFT OUTER JOIN`.
- Advanced query builder: foreign keys are shown in the diagram: a column that is one
  says where it points (`cust_id → cust.id`), and a dotted line links two tables of the
  diagram by a foreign key the query doesn't join on; a click on it joins them.

## 1.62.5 — 2026-11-15

- A sidebar button at the far left of the top bar hides the left sidebar (the page takes
  the whole width) and shows it again; the browser remembers which.
- Advanced query builder: **All** in *Show* puts every row of the result in the grid (up
  to 1,000,000; the most a grid gets was 100,000).

## 1.62.4 — 2026-11-15

- **Projects** is renamed **Advanced query builder** (its tab, ☰ menu item and page); it
  still holds projects, and the README anchor `#projects` still works.
- Advanced query builder: when a query has run, a line under the rows read per table says
  how many rows the query returned (counted up to 10 million), also when the grid shows
  fewer; the bar above the grid says e.g. "100 of 2,345 rows shown".
- Advanced query builder: the export buttons of *Results and export* are the coloured
  file-type icons (Excel, CSV, JSON, XML, all formats) used for *Export all tables*.

## 1.62.3 — 2026-11-15

- **Download** after an export (a project's, the Data tab's, a DDL export, a backup and a
  saved container log) is a small button with a download icon instead of a link, beside
  the file's path.

## 1.62.2 — 2026-11-15

- **Projects**: a compress button in each table's heading of the query diagram shows only
  its ticked and joined columns (*+N hidden* under them brings the rest back); kept with
  the query's layout, and *Arrange* allows for it.

## 1.62.1 — 2026-11-15

- **Projects**: the query designer's join lines are labelled with the columns they join
  (`STK_NO -> inventory_no`, in the order of the `ON`); the labels sit above the tables
  and a click on one opens the join.
- **Projects**: the *Query*, *Column definitions* and *Results and export* sections fold
  and unfold from their headings, remembered in the browser.
- **Projects**: a table with more than 60 columns expands to show them all from *+N more*
  under its columns (it no longer overlaps the last column).
- **Projects**: the join dialog names the outer joins — *LEFT OUTER*, *RIGHT OUTER*,
  *FULL OUTER* — and writes them as `LEFT OUTER JOIN` (a typed `OUTER` is kept, no longer
  rewritten to `LEFT JOIN`). *LEFT OUTER* keeps every row of the first table chosen in the
  dialog even when it comes later in the FROM (it was taken as the SQL's left side).

## 1.62.0 — 2026-11-14

- **Projects** (☰ → Projects): link several saved connections of different types (e.g.
  Firebird, MariaDB and SQL Server) under aliases, choose their tables, and query them
  together with **one SELECT** that joins tables of different databases (`alias.table`).
  - The rows a query needs are read from each database (only the columns used, simple
    conditions also applied at the source), copied into private SQLite files and the
    query runs there, in SQLite's SQL. Limits per table, in all and in time stop a query
    with a message naming the table; progress per table and *Cancel*.
  - Results in the grid; exports to Excel, CSV, XML, JSON or all four hold every row of
    the run shown, in `<export folder>/projects/<project>/`.
  - **Query designer**: the diagram and the SQL stay in step both ways. Drag tables from
    the left, drag a column onto another to join, a join dialog (type, operator, columns),
    join suggestions from keys and names, output columns, filters (AND/OR), sorting,
    grouping, totals, DISTINCT and LIMIT; read-only for SQL it can't hold; undo/redo;
    arrange, zoom, fit; keyboard access; suggestions in the editor.
  - Saved queries per project, with versions and their diagram layout.
  - A project opens with every password-protected linked connection's password (or the
    superuser's); its data is sealed with its own key, split over those connections.
  - Read-only, three times over: one SELECT only (no ATTACH, PRAGMA…), cactusdb's own
    SELECTs to the sources through the read-only paths, and a read-only, `query_only`
    connection to the copies. Integration tests run it against MariaDB, PostgreSQL, SQL
    Server and Firebird for every release.
  - Opening a project disconnects the connected database and connecting closes the
    project, asking about unsaved changes first.
- Deleting a saved connection that projects use warns first, naming them.
- **`setup.sh` checks the release signature without OpenSSL 3** too: with Perl (Ed25519,
  RFC 8032, using Perl's own modules), which macOS (whose `openssl` is LibreSSL) and most
  Linux systems have. Only a system with neither still checks just the checksum, and says so.
- README: the security notes said `setup.ps1` needs OpenSSL 3 to check the signature; it
  checks it itself since 1.61.3.

## 1.61.3 — 2026-11-14

- **`setup.ps1` checks the release signature itself**, in PowerShell (Ed25519, RFC 8032),
  so Windows no longer needs OpenSSL 3 for it; a changed `SHA256SUMS` or signature isn't
  installed.
- **PDF export on older browsers** (Safari before 16.4, Firefox before 113, which lack
  `CompressionStream`): the picture in the PDF is a JPEG of quality 0.95 instead of failing.
  Other browsers keep the lossless picture.
- **Builds always use Go 1.26.0** (`GOTOOLCHAIN` in `build.sh`), so a release rebuilds byte for
  byte whatever Go is installed.
- The SQL Server/Oracle column-type check and the Acrobat check run for **every published
  release**, next to the install check; the Acrobat check fails unless Reader shows the PDF.
- The git history no longer holds the 1.61.0 binaries that were in `dist/` (about 60 MB).

## 1.61.2 — 2026-11-13

- **Reproducible builds:** `build.sh` no longer stamps the git commit and its "modified" flag
  into the binaries (`-buildvcs=false`). Building a release's tag again with the same Go
  version gives byte-identical files, so its `SHA256SUMS` can be checked against the source;
  before, a binary built before the release commit could never be rebuilt identically.

## 1.61.1 — 2026-11-13

- **DB Relationships on Oracle:** a `NUMBER(10)` column's type is shown as `number(10)`, no
  longer `number(10,0)`.
- Column types checked in a browser on all six engines: SQL Server and Oracle in a new GitHub
  Actions workflow (*relationships column types*, run on demand), next to PostgreSQL,
  MariaDB/MySQL and Firebird.
- README: how to put the release key back from its copy in the login Keychain.

## 1.61.0 — 2026-11-13

- **Binaries are published as GitHub releases** (tag `v<version>`) instead of being committed
  to the repository, which had grown by about 310 MB with every version. *Install and
  restart* downloads from the new version's release and checks its signed `SHA256SUMS`;
  `setup.sh` and `setup.ps1` install the latest release, or the one in `CACTUSDB_VERSION`
  (replacing `CACTUSDB_REF`). The download links in the README and in *Check for update* point
  at the latest release.
- **cactusdb 1.60.0 and older** update from `dist/`, which kept version 1.61.0 for them.
  *Correction:* they only install a file of exactly the version in `VERSION`, so this worked
  only while 1.61.0 was the latest; `dist/` no longer holds binaries. Update them once with
  `setup.sh` / `setup.ps1` and restart them (see *Install* in the README).
- **A server without internet access:** GitHub doesn't let a page download a release file
  itself, so *Install and restart* links to the file and asks you to choose it once
  downloaded; it is then sent to the server as before, with its checksum read from
  `release/SHA256SUMS`.
- `build.sh` builds into `release/` (only `SHA256SUMS` and its signature are committed);
  `release.sh` publishes `v<version>` before `main` is pushed, so a running cactusdb never sees
  a version whose files aren't there yet. `deploy.sh` and `deploy-container.sh` take the Linux
  binary from `release/`.
- A GitHub Actions workflow installs every published release with `setup.sh` on Linux and
  macOS and `setup.ps1` on Windows (PowerShell 5.1 and 7), and fails unless the release
  signature was checked.
- Checked on real databases: the column types in *DB Relationships* on PostgreSQL,
  MariaDB/MySQL and Firebird; the exported PDF in Chrome's viewer (PDFium, as in Edge) and in
  pdf.js (as in Firefox).

## 1.60.0 — 2026-11-13

- **DB Relationships:** an expanded table lists each column's **type** next to its name
  (`varchar(100)`, `numeric(12,2)`, `timestamp with time zone`…), on SQLite, MySQL/MariaDB,
  PostgreSQL, SQL Server, Firebird and Oracle.
- **Export as PDF:** next to *Export view*, **PDF** downloads the view as a PDF of one page,
  with the picture in it lossless at three times the screen's sharpness.
- The **legend** (line kinds, crow's feet, the N:M badge) is part of the exported picture and
  PDF, under the drawing; expanded tables are exported with their columns' types.

## 1.59.2 — 2026-11-13

- **E-mail server:** a saved user name is shown like the saved password (`•••••••• saved`,
  *Leave empty to keep it*) and is no longer sent to the page. *Send test e-mail* without an
  address sends to the saved user name.
- **Schemas with a dot in their name** (PostgreSQL, SQL Server, Oracle) work: cactusdb notes
  them when it connects and splits `my.schema.orders` after the schema, so their tables open,
  export, back up, compare and migrate; quoted names with a dot in queries are read whole for
  the relationships.

## 1.59.1 — 2026-11-13

- `setup.sh` and `setup.ps1` check the release signature of `dist/SHA256SUMS` where OpenSSL 3
  is installed (Linux, Homebrew, Git for Windows), and say so when they can't.
- The usage log no longer records what is typed in filter and search boxes, only that one was
  set or cleared.
- Connecting to a PostgreSQL, SQL Server or Oracle database with a schema that has a dot in
  its name warns that the objects of that schema can't be handled correctly (objects are
  named schema.name), instead of failing on them later without saying why.

## 1.59.0 — 2026-11-13

Security:
- **Releases are signed.** `build.sh` signs `dist/SHA256SUMS` with an Ed25519 key kept outside
  the repository; the binaries carry its public key and install an update from GitHub only
  when `dist/SHA256SUMS.sig` checks out. (This version is the first to check; it installs
  updates signed with the key it was built with.)
- **Install and restart** asks for the superuser password when one is set.
- **CSV exports** put a `'` before text that starts like a spreadsheet formula (`=`, `+`, `-`,
  `@`, tab), so Excel shows it instead of running it; numbers stay as they are.
- **Exported files** are readable only by the user cactusdb runs as (files 0600, folders 0700).
- **The container image runs as an unprivileged user** (65532) when started by hand; deploy.sh
  and Kubernetes keep passing the user to run as (rootless Podman runs as you). Its `conn/`
  and `export/` folders are sticky, so one user can't remove another's files.
- Update downloads are written to a new file, never through a link left in their place.
- Redis `KEYS` is refused (it blocks the server): use `SCAN MATCH`.

Fixes:
- A connection renamed or deleted while one of its queries runs no longer races with it.
- Cosmos DB containers are named `database/container` (ids may hold dots; `database.container`
  still works); Couchbase buckets with dots in their names work; Couchbase index names with a
  backtick are shown correctly.
- PostgreSQL `UNLOGGED` tables show as such in definitions and DDL, and compare reports and
  syncs (`SET LOGGED`/`SET UNLOGGED`) the difference.
- Migrations: MySQL `TINYINT(1)` becomes a small integer, not a boolean (it holds -128..127);
  MySQL and SQL Server spatial types are copied as binary; PostgreSQL `bit(n)` values are copied
  as their bits and `money` values as numbers; a decimal without a precision (PostgreSQL
  `numeric`, Oracle `NUMBER`) is kept unbounded where the target allows it and noted where
  it gets a fixed one; MySQL zero dates become NULL where the column allows it.
- A BigQuery query that is given up on (cancelled, timed out) is cancelled on BigQuery too.

## 1.58.1 — 2026-11-13

- MongoDB: `.collation({locale: "en", strength: 2})` is applied (it was accepted and quietly
  ignored, so case-insensitive finds returned other rows). `/a[/]b/` regular expressions and
  `\uD83D\uDE00` (characters beyond U+FFFF) in queries are read correctly.
- Redis: key groups of keys with `[ ] * ? \` in their names list the right keys.
- Migrations: a PostgreSQL index's `INCLUDE` columns are no longer made key columns (which
  weakened a unique index); MySQL zero-date defaults (`'0000-00-00 …'`) are left out with a
  note instead of failing the table; a SQLite foreign key to a composite primary key maps
  each column to the right key column; long names are shortened at a whole character; a new
  SQLite database file is created only if it doesn't exist at that moment.
- Database containers: a new data folder cactusdb can't give to the database's user is given
  to it from a short-lived root container, and opened to everyone only if that fails.
  *Purge* refuses well-known system folders (`/var/lib`, `/usr/local`…) and compares folders
  without regard to case on Windows and macOS.
- Memory: the details cactusdb keeps per open database are dropped when it is closed.

## 1.58.0 — 2026-11-12

Security:
- **The read-only query check can no longer be fooled** by SQL Server and PostgreSQL nested
  comments, PostgreSQL `E'…'` strings, Oracle `q'[…]'` strings, MariaDB `/*M! */` comments or a
  `]]` inside a SQL Server `[name]`. A comment, string or quoted name that is never closed is
  refused. Also refused: `dblink_*` (a second session outside the read-only transaction),
  advisory and named locks, replication slots, `pg_promote`, `pg_switch_wal`, statistics
  resets, large-object writes, Oracle `WITH FUNCTION`, Athena `UNLOAD`/`OPTIMIZE`.
- Neo4j: a `CALL` of a procedure with a quoted name (`` `apoc`.`load`.`json` ``) is refused.
- **Requests from other websites are refused** (CSRF): anything that changes something must
  come from cactusdb's own page, and JSON requests must say they are JSON. Pages can't be
  framed by other sites, and links out carry no referrer.
- A saved connection's password is only used for the same engine, server, port, user name
  and options; the saved e-mail server password only for the same server, port, security
  and user name. Otherwise it must be typed again.
- BigQuery: a key is only ever sent to `*.googleapis.com`; a key file on the server is read
  up to 1 MB.
- At most two Argon2 password checks run at once, and a burst of sign-in guesses gets a few
  tries, not one each (a flood could run the server out of memory). The 5 tries of an
  e-mailed sign-in code now hold when guesses are sent all at once.
- Unknown user names are no longer written to the log on a failed sign-in. Messages show the
  signed-in user's own name, not a name the page sends.
- Table, view and connection names written in SQL comments of backups, DDL exports, compare
  and migration scripts can't break out of the comment with a line break. The `.sql` inside a
  backup `.zip` can't be named outside the folder it is unpacked in.
- An update without `SHA256SUMS` on GitHub is not installed; `setup.sh` and `setup.ps1` now
  check the checksum. `deploy.sh` passes secrets to Docker by name (not on the command line)
  and downloads the Docker installer to a private temporary file.
- The sign-in cookie is marked Secure behind an HTTPS proxy (`X-Forwarded-Proto`).

Fixes:
- Opening a big MySQL or PostgreSQL table no longer reads the whole table on the server
  after the first rows are shown.
- Oracle `DATE` values (and SQLite dates with a time) keep their time of day.
- `NaN` and `Infinity` (PostgreSQL `numeric`, floats) show as text instead of an empty answer
  or a failed JSON export.
- The grid draws 2,000 rows at a time with **Show more**, so 100,000 rows no longer freeze
  the page; sorting still sorts them all.
- A slow table or query result can no longer replace a newer one, or land after a
  disconnect or on another connection. A saved query form is closed when the connection
  changes (it could be saved to the other one). A connection the server closed (after a
  restart) is shown as disconnected instead of an error on every click.
- Renaming a protected connection moves its exported files with it, so they stay protected.
- PostgreSQL partitioned and inherited tables are copied once by migrations and backups
  (they were copied once through the parent and again per partition).
- Migrations to MySQL/MariaDB keep a row whose id is 0; views that read functions are
  created after the functions; views are created in dependency order; a parser error on
  odd code fails the migration instead of crashing cactusdb.
- Compare keeps `Users` and `users` apart on databases where they are different tables.
- Oracle objects whose names start with `SYS` and another letter (`SYSTEM_CONFIG`) are no
  longer hidden.
- Table definitions work on PostgreSQL 11 and older. Missing rows in DDL exports after a
  network error are reported instead of a short script. IPv6 server addresses connect.
- Redis keys with non-ASCII characters or `\xHH` escapes work; the key listing reads at most
  1,000 fields of a hash and 64 kB of a string.
- Informix table names that need quoting are quoted. An Access query with a lone quote is an
  error, not a crash. `new Date(0)` in a MongoDB query works.
- Excel exports cut over-long cells at a whole character. Assumed relationships are found
  much faster on big schemas. The log viewer no longer mixes two logs, the install guide's
  copy buttons work over plain HTTP, and a lost migration stops polling after a minute.

## 1.57.2 — 2026-11-12

- All binaries rebuilt; nothing else changed.

## 1.57.1 — 2026-11-12

- Code comments and documentation describe cactusdb on its own; nothing else changed.

## 1.57.0 — 2026-11-12

- New **Full DDL** tab: the DDL (`CREATE` statements) of every object of the connected
  database as one script, shown in the main area (not a pop-up), with syntax colouring,
  **Reload**, **Copy** and **Download .sql**.
- **Sign-in page**: *Show what I type* is now a small eye button inside each password box,
  showing or hiding that box only.

## 1.56.0 — 2026-11-12

- **After an upgrade every open page reloads into the new version by itself**, also with a
  query typed, a form open or in a background tab (it used to only offer Reload then), within
  about 10 seconds. It keeps the query in the editor, the tab, the saved query form with its
  changes, and opens the connection again: a saved one asks for its connection password, a
  database file opens by itself. No password is kept for the reload.

## 1.55.0 — 2026-11-12

- The **saved query form** is no longer a pop-up: it opens in the main area in place of the
  tab's page, with **← Back** (and Cancel, Esc or another tab) to go back; changes not saved
  are asked about first.
- **Saved queries list**: the buttons (run, edit, versions, delete) and Export are now on the
  left of each query's name.

## 1.54.4 — 2026-11-12

- Saving a query no longer closes the dialog: it becomes *Edit saved query* with the new
  version listed and *Saved … (version n)* shown, to go on editing, executing and saving.
- The **query diagram** is drawn in the saved query dialog too, with its own *Query
  diagram* switch to hide or show it (the Data tab keeps its own switch).
- The query diagram is drawn at its natural size (no longer blown up for two tables), with
  room between the tables for what is written on the lines.

## 1.54.3 — 2026-11-12

- The query of the Save / Edit saved query dialog gets the same suggestions as the Data
  tab's editor: the columns after `t3.`, the tables after FROM or JOIN, aliases and
  keywords (↑ ↓, Enter or Tab, Esc closes the list but not the dialog, Ctrl+Space).

## 1.54.2 — 2026-11-12

- Saved query dialog: **Hide rows** / **Show rows** collapses and expands the rows of
  Execute (hidden, the query fills the dialog), and while they show the query can be
  resized by dragging its bottom edge (the rows take the rest; the height is kept).

## 1.54.1 — 2026-11-12

- A new build of 1.54.0 for every platform, with no changes to what cactusdb does. It
  includes everything since 1.52.0: the ER diagram arrangement, saved views and Export view
  in DB Relationships, query suggestions with the query diagram in the Data tab, and
  Execute in the saved query dialog.

## 1.54.0 — 2026-11-12

- **Execute** in the Save / Edit saved query dialog (or Ctrl+Enter in its query): runs the
  query as written there, read-only, and shows its first 100 rows under it, without saving
  or closing the dialog. The rows grey out once the query is changed.

## 1.53.0 — 2026-11-12

- **Query suggestions in the Data tab**: after `t1.` the columns of `t1`'s table, after
  FROM / JOIN the tables and views, elsewhere the columns of the query's tables, its
  aliases and keywords, in a list at the cursor (↑ ↓, Enter or Tab, Esc, Ctrl+Space).
  The columns are read once a connection from the catalog (`/api/columns`).
- **Query diagram** beside the query: its tables and the conditions that join them, 1 or N
  at each end from the keys, a table joined to nothing marked.
- **DB Relationships arranged as an ER diagram** (*Rearrange*): the tables referred to above
  those that refer to them, in tiers wrapped into rows and columns, lines at right angles
  sharing a lane per table and passing rows by in gutters, never through a box. A table's
  column is written once on its line (`brn_no`). Once 1:N / N:M is worked out, the ends get
  crow's feet, with the end referred to marked **exactly one** (mandatory, the referring
  columns are NOT NULL) or **zero or one** (optional, they may be empty); the columns' NULL
  rule is now read for every database. A table that three or more tables refer to alone is drawn with them as one
  block (one line, `brn_no (27 tables)`). Junction tables (many to many, also a
  table with itself: `employee_managers`) are marked **N:M**.
  *Arrange: Free* keeps the previous arrangement. Dragged objects stay put until Rearrange.
- **Saved views**: *Save view* keeps what is drawn under a name (tables chosen, types and
  switches, tables expanded, arrangement, moved objects, zoom), and **View** draws it again.
  They're kept on the server for a saved connection, sealed with its queries, or in the
  browser otherwise.
- **Export view** downloads only the view drawn, named after the view.
- SQLite: a view that no longer works costs only its own columns in DB Relationships, not
  every table's.

## 1.52.0 — 2026-11-12

- **DB Relationships**: each foreign key and assumed relationship shows **the columns it
  joins** on its line, and **Work out 1:N / N:M** (only when clicked) marks it one to one,
  many to one, one to many or many to many, with 1 or N at each end: keys say so, other
  columns are checked for duplicate values with a read-only GROUP BY.
- **Expand a table** (▸, or *Columns* for all) to see its columns, keys and joined columns
  marked, with the lines joining the rows of their columns; views too.
- **Choose tables**: draw only the tables (and other objects) you tick, optionally with
  what they link to.
- **Relationships assumed from the DDL**: the joins in views, procedures, functions and
  triggers (`a.x = b.y`, aliases resolved) link the tables and views they join, noted
  *joined in …*, before the ones assumed from column names. A table named after a column
  (`CLIENT` for `CLIENT_NO`) is now taken before another table that has it as its key.
- Several relationships between the same two objects are drawn side by side.

## 1.51.0 — 2026-11-12

- **DB Relationships** are read only when you click **Generate Relationships** in the tab,
  never when you connect, open the tab, connect again or refresh the objects.
- **Relationships assumed from column names**, for databases without foreign keys (MyISAM,
  older designs): a table's key column found in other tables (`CLIENT_NO`), or, without
  keys, the table whose name the column starts with or that has it first (`INV_NO` →
  `INVOICE`), and `customer_id` / `CustomerID` → `customers.id`. Drawn dash-dot purple,
  counted under the title, listed at the side, and switched off with *Assumed from column
  names*. Generic names (`id`, `name`, `status`…) never link tables.

## 1.50.0 — 2026-11-12

- **DB Relationships**: a new tab draws every object of the connected database (tables,
  views, triggers, procedures, functions, packages, generators / sequences, domains,
  exceptions…) with lines for foreign keys (with their columns), the tables triggers fire
  on, and what views, procedures, functions and triggers use, read from the database's own
  catalog (Firebird, PostgreSQL, SQL Server, Oracle) or found in the source (MySQL,
  MariaDB, SQLite, PostgreSQL function bodies; dotted). Drag, pan and zoom; click an object
  for its relationships, *Only what is around it* for a large database, double click to
  open it; switch types on and off, find an object, download the picture (PNG).
- The tabs row scrolls sideways on a narrow screen instead of widening the page.

## 1.49.0 — 2026-11-11

- **Events**: a new button in the top bar, next to 💬 Messages, lists what happened in
  cactusdb, newest first and by day: messages sent (to whom, never what), e-mails sent
  (never a sign-in code), sign-ins, sign-outs and **failed sign-ins** (wrong password,
  wrong code, too many tries, not yet approved, wrong superuser password), passwords set
  and reset, requests for access, users added, approved, rejected and deleted, **data
  exported** (tables, queries, all tables, DDL, backups, downloads), **files deleted**,
  saved connections **added, changed or deleted** (and connecting), saved queries,
  settings, containers, and cactusdb starting, updating and shutting down. Each shows the
  time, who (the signed-in user, or the page's name), the IP address and what happened;
  failed ones are red. Filter by kind, day, *Only failed* or a search; new events come in
  while it is open. Kept for 90 days, stored encrypted (only the time and kind are
  readable in the file); with `--remotelogin` only signed-in users see them. One card per
  event on a phone.
- **`--remotelogin` users are stored encrypted**: of a user only the e-mail address is
  readable in `cactus.conn.db`. Their name, password hash, status, reason, who added them
  and dates are one record encrypted with cactusdb's key (AES-256-GCM), and so are the IP
  addresses of sign-ins. The users of 1.48 are encrypted at the first start, and the file
  is vacuumed so no plain copy remains.
- On a phone the top bar leaves out its animation, so its buttons fit.

## 1.48.1 — 2026-11-10

- **The `--remotelogin` sign-in page is redesigned**: a green side with what cactusdb
  does (24 database engines, read-only, exports, saved queries, compare and migrate,
  backups) and its source, github.com/albievan/cactusDB, with the wave lines; the form on
  paper with cactusdb's logo, *Show what I type*, the version and *Source on GitHub*. Also
  for the code, new password, reset, request-access and set-password steps. Dark when the
  system is, and one column on a phone. Signing out says *You signed out.*

## 1.48.0 — 2026-11-10

- **Signing in first: `--remotelogin`.** Started with it, cactusdb shows only its sign-in
  page until you sign in; every other request is refused.
  - The first user is **admin / admin**, and signing in with it asks for a new password
    straight away. `cactusdb --resetadmin` sets it back to admin.
  - Every other user is an **e-mail address**. After the password, cactusdb e-mails an
    **8-digit code**, asked for on the next screen; **Send a new code** sends another.
  - **☰ → Users** (any signed-in user): add a user by e-mail address, and they are e-mailed
    a link to set their password, valid for one hour. Approve or reject requests for
    access, send a link again, delete users, change your own password.
  - The sign-in page has **Forgot your password?** (an e-mailed reset link, one hour) and
    **Request access** (approved by a signed-in user; the person is then e-mailed).
  - ☰ → **Sign out**. Passwords are stored as Argon2id hashes, codes and links as hashes of
    random tokens; wrong passwords are slowed down. Errors reach the page as 200 with the
    status in a header, as everywhere in cactusdb.
- **☰ → E-mail server**, set up like a mail client: Gmail, Outlook / Microsoft 365 or Custom
  presets with a hint, host, port, security, user name, password (stored encrypted),
  Send as (with Gmail's and Microsoft 365's warnings), *Use this server for all e-mail*, a
  setup guide per provider, and a test e-mail. Plus the address cactusdb's e-mailed links
  start with.
- Fixed in the README: a page that goes quiet leaves the people list after about two and a
  half minutes (since 1.47.0), not one.

## 1.47.0 — 2026-11-10

- **JSON and XML previews in their own format**: the preview of an exported JSON or XML file
  shows the file as it is written, coloured (keys, strings, numbers, true/false/null; tags,
  attributes and values), instead of a table. A JSON file written on one line is laid out
  indented, keeping every value exactly as written.
- **Exported files: filter by date**: the new **Exported** list next to *Connection* shows
  every day files were exported on, newest first, with their number (for the chosen
  connection). Pick one to show only that day's files. Remembered in the browser like the
  other filters.
- **Fixed: a direct message didn't always pop up on the other person's screen.**
  - A message that came while a window was open (Save query, Drivers…) went away with the
    window when it was closed, and one shown on the page was hidden under a window opened
    afterwards. Messages, and the conversation opened with **Reply**, now always show on
    top, moving with the windows as they open and close.
  - A message closed itself after 20 seconds, so it was missed by anyone not looking. It now
    stays until it is read (**Reply**, or **✕**).
  - A tab in the background shows the number of new messages in its title, and checks for
    messages as soon as it is shown again.
  - A browser checks in from a background tab only about once a minute, and after 75 seconds
    cactusdb counted the page as closed: messages to it were refused, and it came back under
    a new address. cactusdb now waits 150 seconds, and a page that comes back keeps its
    address and is given the messages sent to it meanwhile.

## 1.46.2 — 2026-11-10

- **⏻ Shutdown moved to the ☰ menu**: it is the last item of the menu at the bottom left,
  under *Check for update*, instead of a button in the top bar. It still asks first, and is
  only there for a cactusdb started with `--runas background`.

## 1.46.1 — 2026-11-10

- **Fixed: cactusdb on a server stopped answering for about five minutes after Check syntax
  showed a MariaDB syntax error.** cactusdb answered in 1 ms; then a firewall or
  intrusion-prevention device on the way blocked the computer from cactusdb's port for five
  minutes (the server's log has no line from it in that time), as it does after an HTTP 403.
  MySQL's and MariaDB's *You have an error in your SQL syntax* is a classic sign of SQL
  injection to such devices. The page now receives every error message escaped
  (`\u0059\u006f…`): it shows the same text, but the device doesn't find it. Other clients,
  such as scripts, still get errors as plain text.

## 1.46.0 — 2026-11-10

- **Query versions**: every save of a saved query is kept as a version (v1, v2, …, the newest
  100), encrypted like the query. The list shows each query's version and has a 🕘
  **Versions** button; *Edit saved query* has a **Version** list: pick one to load it into
  the form, and **Save** to make it current again (as a new version, so none is lost).
- **Save or discard**: **Cancel** or Esc after changing anything in the save query dialog
  asks whether to save the changes, discard them or keep editing.
- **Save checks the query first**: the database checks it (as **Check syntax** does), and a
  query that isn't valid isn't saved.
- **Check syntax on Firebird** no longer starts the query: Firebird prepares it, as SQLite,
  PostgreSQL, MySQL and MariaDB do, so a sorted query over a large table is checked at once
  instead of running until the time limit. The time limit of the databases that still have
  to start a query (Oracle and the others) is 15 seconds instead of 30.

## 1.45.0 — 2026-11-10

- **Check syntax** in the Save query / Edit saved query dialog: asks the connected database
  whether the query is valid (syntax, tables, columns) without running it. SQLite,
  PostgreSQL and its relatives, MySQL and MariaDB prepare it; SQL Server describes it
  (`sp_describe_first_result_set`); other databases start it read-only and stop it as soon
  as its columns are known. Shows the database's own error, or that the query is valid.
  The read-only check comes first, as when saving or running a query.

## 1.44.1 — 2026-11-10

- The **Save query** / **Edit saved query** dialog fills the browser window and resizes with
  it; the query box takes all the extra height, so a long query is easy to read and edit.

## 1.44.0 — 2026-11-09

- **Direct messages** between the people using cactusdb: pick someone in the people list
  (💬 on their row) or under **To** in 💬 **Messages**, write, and press Enter. Only that
  page gets the message, as a notice with **Reply**, with an unread count on the 💬 button;
  they answer in the same conversation. Messages are held in memory only, never logged or
  stored, and forgotten once both pages are closed. An optional **name** is shown to the
  others next to your IP.

## 1.43.0 — 2026-11-09

- **Who is using cactusdb**: a people button in the top bar with how many pages have
  cactusdb open (every browser tab, from any computer), green when someone else is using it.
  Its list shows each page's **client IP**, browser, when it was opened and when it was last
  heard from. The log notes each page opening and closing.
- **Notices to everyone connected** when someone adds, changes, renames or deletes a saved
  connection, adds, changes or deletes a saved query, deploys a database container (started,
  ready or failed) or updates cactusdb: a notice on every other page with the client IP, the
  time and what changed, and the saved connections, saved queries or containers are loaded
  again there. The last ones are listed under *Changes by others*.

## 1.42.2 — 2026-11-09

- **Show password** (eye) buttons in the connection dialog when **editing** a saved
  connection, as well as when adding one: on the database password, the new connection
  password and its confirmation. They show only what you type (the saved password is never
  sent to the browser), and everything is masked again when the dialog closes.

## 1.42.1 — 2026-11-09

- **Fixed:** a saved connection's **edit** (pencil) and **delete** (bin) buttons connected to
  the database instead, asking for the password to connect, when the click landed on the
  icon. They now open the connection for editing and ask before deleting, whichever part of
  the button is clicked. The Clear button of the export folder note had the same fault.

## 1.42.0 — 2026-11-09

- **A container's log**: lines about an error, a failure or a warning are shown in **red**,
  and **All lines** / **Errors only** (with how many) switches between the whole log and just
  those; the choice stays while the log is live. Informational lines are left alone.
- **Compact Bootstrap button groups** with icons for every row of buttons: a saved
  connection's connect, edit (pencil) and delete (only ▶ until hovered), a saved query's
  run, edit and delete, and an exported file's preview and delete.

## 1.41.1 — 2026-11-09

- A container's page and the Migrate page use the **whole width** of the main area (they
  stopped at 1,100 pixels). On a wide screen the container's settings and environment are
  side by side, and its log is as tall as the window allows.

## 1.41.0 — 2026-11-09

- **Dashboard: potential issues in red.** Figures and rows that may be a problem are drawn
  in red with a red glow and listed at the top (click one to scroll to it and focus it):
  connections or space over 85 % used, cache or buffer pool hit rates under 90 %, deadlocks,
  conflicts, slow queries, blocked requests, waiting locks, many failed connections,
  statements running over a minute, tables with many dead rows, large unused indexes,
  Firebird forced writes off or a long-open transaction, and SQLite files that are mostly
  free space. Otherwise it says no potential issues were found.

## 1.40.1 — 2026-11-09

- Connected but no table picked yet: the Data tab shows an animation instead of the still
  cactus: an arrow nudges towards the tables on the left while a table beside the swaying
  cactus fills in, row by row. It follows light and dark mode and stays still with *reduce
  motion*.

## 1.40.0 — 2026-11-09

- **DB container deployment**: a **Restart** choice below *Reachable from other computers*
  (Docker): **Unless stopped** (the default, as before), **Always**, **On failure** or **No**.
  The container page's settings show the policy it has. Hidden for Kubernetes, which always
  restarts a deployment's pods.

## 1.39.0 — 2026-11-09

- **Dashboard**: when the connected database has statistics cactusdb can read (PostgreSQL
  and its family, MySQL, MariaDB, SQL Server, Azure SQL, Firebird, SQLite, Oracle), a
  **Dashboard** button in the top bar opens a **Dashboard** tab in the main area: version,
  uptime, size, connections, activity, cache hit rates, running queries, the largest tables,
  waits, locks, settings… as cards (with bars for percentages) and tables, measured again
  every 10 seconds while shown (**Live**), from the database's statistics views only. What
  the connection may not read is listed as not available, with the reason.

## 1.38.0 — 2026-11-09

- **DB container deployment**: the deployed containers are in a **table** (container,
  database, runs on, port, state, status) **sorted by any column** (click its heading, again
  for the other way) with a **search by container name**; each row's buttons (view, add
  connection, logs, remove) are always shown, not only on hover.
- **How to install Docker or Kubernetes on this server**: steps for the server's OS,
  processor (amd64 or arm64) and Linux distribution, one tab each for Docker CE, Docker
  Desktop, k3s and Kubernetes (k8s), with the commands to copy. Open when neither Docker nor
  Kubernetes was found.
- Each **saved connection shows when it was saved** (date and time) next to its name, and in
  its hint.
- The **sidebar can be resized**: drag its right edge; the width is remembered in the
  browser, and a double-click on the edge restores the usual width.

## 1.37.0 — 2026-11-09

- **A container's log** on its page is shown **newest first** (a message over several lines
  keeps its lines in order) and **live**: new lines come in every 3 seconds, at the top,
  while the view stays there; untick **Live** to stop. **Export** saves the whole log to
  `<export folder>/<container>/log/` (a new *Log* type on the Exported files page) and
  **Download** downloads it as a `.log` file. The password asked for is the superuser's,
  kept while the page is open. The log in the containers list is newest first too.
- A **hidden value** of a container's environment (a password, key or token) has an eye
  button: after the superuser password, asked every time, it shows the value (on
  Kubernetes from the deployment's Secret); clicking again hides it. Each reveal is logged.

## 1.36.3 — 2026-11-08

- The type groups of the saved connections **open and close** from their heading (a chevron
  shows which are open), in the menu and the sidebar alike; several can be open at once, and
  all start closed when cactusdb is opened in the browser.
- Opening or closing something in the menu no longer closes the menu.

## 1.36.2 — 2026-11-08

- **Saved connections are grouped by the type of database** (Firebird, MariaDB, SQL Server…,
  each heading with how many there are) and sorted by name, in the menu and in the sidebar.
- Hovering over a saved connection shows a hint with its **whole name** (which the list may
  cut off), its type and, for the superuser, where it connects to.
- README: the menu items are named as they are now, without the old emoji.

## 1.36.1 — 2026-11-08

- The top bar shows the type of the connected database (e.g. *PostgreSQL*, *Firebird*) in a
  label with a database icon next to *read-only*; it goes away on disconnect.

## 1.36.0 — 2026-11-08

- **The interface is built with Bootstrap 5.3.8** (the latest stable release) and **Bootstrap
  Icons 1.13.2**, embedded in the binary (`web/vendor/`): the page still loads nothing from
  the internet. Light or dark follows the system, in cactusdb's colours.
  - Buttons, button groups (container actions, script and connection), toggle buttons (the
    object types, file types, Migrate and Compare options), switches (Live, Newest first,
    Problems only, the analytics settings), form controls, input groups (show password, list
    databases), tabs, tables, cards, alerts, progress bars (striped and moving while the size
    is unknown), spinners and toasts are Bootstrap components; dialogs keep the browser's own
    `<dialog>` in Bootstrap's modal look, with its close button.
  - Every compact or icon button uses a Bootstrap icon instead of an emoji, a symbol or a
    drawn icon: the menu, refresh, run, save, download, start, stop, restart, delete, purge,
    view, logs, add connection, copy, preview, the export formats and the object types.

## 1.35.2 — 2026-11-08

- **Folder setup → Connection database**: *Move it to* starts with the database's current
  place instead of being empty; moving to that same place says so before asking.
- A new path without an extension (like the dialog's own example,
  `/Users/you/cactusdb-data`) is now a folder for `cactus.conn.db`; before, it became a
  file of that name.

## 1.35.1 — 2026-11-08

- **Migrate** no longer stops with "this connection was saved before the superuser password
  was set…": when the source or target connection was saved before the superuser password,
  cactusdb asks for that connection's own password once (a wrong one is asked again) and
  goes on; from then on the superuser password opens it too.
- A 👁 **Show password** button in the superuser password fields (Migrate, the container page
  and DB container deployment) and in the connection-password prompt; a cleared field is
  masked again.
- The *Use the superuser password instead* checkbox no longer shows in prompts that don't
  offer it.

## 1.35.0 — 2026-11-08

- **☰ → ⇢ Migrate database** (or the **Migrate** tab): copy a database to a **new** database
  of another type, e.g. Firebird to MariaDB, with its structure, data, views, procedures and
  triggers.
  - From any SQL database (SQLite, MySQL, MariaDB, the PostgreSQL family, SQL Server, Azure
    SQL, Firebird, Oracle, Access, Informix) to MariaDB, MySQL, PostgreSQL, SQL Server,
    SQLite or Firebird. cactusdb creates the new database on the chosen server (a saved
    connection), refuses one that already exists, and needs the superuser password; or it
    only writes the script (.sql) and changes no database.
  - Sequences with their current values; tables with each column's type for the new
    database, defaults, identity columns and primary keys; the rows (batched, committed every
    few thousand, then counted); unique constraints, indexes, foreign keys and checks; the
    identity counters set to go on.
  - Views rewritten for the new database (quoting, names, FIRST/SKIP/TOP/LIMIT, IIF, LIST,
    GEN_ID, CONCAT, ISNULL, PostgreSQL casts and ANY(ARRAY), …).
  - Firebird's procedures, functions and triggers translated to MariaDB/MySQL and to
    PostgreSQL (PL/pgSQL): FOR SELECT loops, SUSPEND, EXCEPTION, EXECUTE PROCEDURE,
    INSERTING/UPDATING/DELETING, WHEN ANY. Between databases of the same kind they are
    copied; other code is listed with its source to rewrite by hand. On MySQL and SQLite the
    generator trigger of a column becomes an auto-numbered column.
  - A report of every object (done, check, by hand, failed, skipped) with its source beside
    what was made of it, the script to download, and *Add as connection* for the new
    database.

## 1.34.1 — 2026-11-08

- **A container's page is a page, not a dialog**: **View** opens it in the main area under
  its own **Container · name** tab, beside Data, Logs and Compare. It measures every 5
  seconds only while shown; **☰ All containers** opens the list and **✕ Close** closes the
  tab (and forgets the superuser password typed there).
- **The buttons beside each deployed container are one compact group with icons**: 👁 View,
  🔌 Add connection, 📜 Logs and 🗑 Remove, each with a hint. The page's own Add connection,
  Logs and Refresh are grouped the same way.

## 1.34.0 — 2026-11-08

- **A deployed container's page** (☰ → 🐳 DB container deployment → **View**, or click its
  name):
  - **Usage**, refreshed every 5 seconds: CPU (percent of one core, with the cores it can
    use), memory (used, of its limit or Docker's memory) and storage (the database files,
    what the container wrote besides them, the image, the volume claim's size, disk and
    network I/O). Kubernetes: from `kubectl top` when the cluster has metrics-server.
  - **Settings**: image and image ID, state and health, created and started, restart policy
    and restarts, ports, data folder or volume, command, limits and labels; on Kubernetes the
    namespace, replicas, service, volume claim and pods. **Environment** variables, with
    passwords, keys and tokens hidden.
  - One compact button row: **Start**, **Stop**, **Restart**, **Delete** (the data stays) and
    **Purge**, each asking first and needing the superuser password. Purge removes
    everything: the container, its data folder and files or its volume (claim) and, when no
    other container uses it, its image; it lists what goes, wants the name typed, and
    refuses a data folder at a disk's root, one level below it, the home folder or one
    holding cactusdb. On Kubernetes, stop and start scale the deployment, and a short pod on
    the node deletes a `hostPath` data folder.
  - **Logs** and **Add connection** there too.
- **New connection: the server's databases.** **☰ List databases** next to the Database
  field lists them (MySQL, MariaDB, the PostgreSQL family, SQL Server, Azure SQL, MongoDB,
  Cosmos DB, Couchbase, Cassandra, Neo4j, Redis, Athena, BigQuery) to pick one. Test
  connection and Save do it too when the field is empty; Save again saves without one.
- **A database is required where the type can't do without one**: SQLite and Access (the
  file), Firebird (path or alias), Oracle (service name) and Informix. The form marks it
  *(required)*, and neither the form nor the server saves or connects without it.
- **The page reloads after an upgrade.** Installing an update could leave the page on
  "Installing…" when the new version started before the page saw it restarting; it now
  reloads. A page open while cactusdb is upgraded some other way (another browser, the
  program replaced on the server) notices within 20 seconds and reloads, or offers
  **Reload** while a dialog is open. The page is served with `Cache-Control: no-cache`, so
  the browser always loads the new one.

## 1.33.0 — 2026-11-08

- **DB container deployment** (☰ → 🐳 DB container deployment): when the cactusdb server has
  Docker (Docker CE or Docker Desktop) or Kubernetes (k8s, k3s), deploy a database server as
  a container: SQL Server 2022, PostgreSQL 17 (also with pgvector), MySQL 8.4, MariaDB 11.4,
  Oracle Database 23ai Free, Firebird 5, MongoDB 8.0, Redis 7.4, Neo4j 5, Cassandra 5.0,
  CockroachDB 24.3 or Weaviate 1.28.
  - Choose where the database files go (a folder on the server or node, or a volume), the
    port, the image tag, the administrator password and, where the image allows, the user
    and database; on Kubernetes the namespace, a LoadBalancer or NodePort service and the
    volume size.
  - Deploying shows each step and waits until the database accepts connections; then
    **Add as connection…** fills in the New connection dialog.
  - The containers cactusdb deployed are listed with Add connection, Logs and Remove (the
    data is kept).
  - Deploying, removing and reading logs need the superuser password. Passwords reach
    docker through its environment and Kubernetes through a Secret, never a command line.

## 1.32.0 — 2026-11-08

- **18 more database types**, grouped in the New connection dialog as *Relational*,
  *Cloud*, *NoSQL* and *Vector*, each with its own form (labels, hints, only the fields it
  uses) and a new **Options** field (`key=value&…`, also `--dboptions` on the command line):
  - Oracle (no Instant Client), Informix (wire listener, SQL passthrough), Microsoft Access
    (`.mdb`/`.accdb` read directly, with a small SQL subset and the SQL of saved queries),
    CockroachDB;
  - Azure SQL Database (Hyperscale, read replica when there is one), Azure Database for
    PostgreSQL, Azure HorizonDB, Amazon Redshift, Amazon Athena, Google BigQuery;
  - MongoDB (MongoDB shell syntax), Azure Cosmos DB (NoSQL API), Couchbase (SQL++),
    Apache Cassandra (CQL), Redis (key groups, SCAN listing), Neo4j (Cypher);
  - PostgreSQL with pgvector, and Weaviate (GraphQL).
- Each is read-only: the server's own read-only mode where it has one (BigQuery dry run,
  Couchbase `readonly`, Neo4j READ transactions, Oracle read-only transactions), and a check
  of every query that lets only reads through.
- Documents are shown with a column per top-level field; definitions describe collections,
  key groups, labels and containers from a sample, with their indexes and options.
- Backup and Compare stay for the SQL databases with their own DDL; they're switched off
  for the others.

## 1.31.0 — 2026-11-07

- **Not connected: day and night**: the sky of the desert scene follows the system's light
  or dark mode. In light mode the sun is animated (a glowing core and slowly turning,
  shimmering rays); in dark mode it becomes a crescent moon that rocks gently, with a soft
  glow, twinkling stars and now and then a shooting star. With *reduce motion* it stays
  still.

## 1.30.0 — 2026-11-07

- **Install an update from the browser**: ☰ → ⬆ Check for update → **Install and restart**.
  The server downloads the binary for its own system from GitHub, checks it against the new
  `dist/SHA256SUMS` and by running it with `--version`, puts it in place (the previous
  version is kept as `cactusdb.old`), stops, and starts the new version with the options it
  was started with. The page follows the download and reloads when the new version answers.
  On Linux and macOS the new version keeps the process id, terminal, log file and service
  manager; started with `--runas background` it stays in the background. If it can't start,
  the previous version is put back.
- **Startup options saved**: every start of the web UI records how it was started (the
  options as typed, the program, folder, run mode, version, process, user and computer, and
  the names of the `CACTUSDB_…` variables) in the new `startup_options` table of
  `cactus.conn.db`, one row per port. The restart after an update reads them from there, and
  the Shutdown dialog shows the real command to start cactusdb again.
- A server without internet access can be sent the binary by the browser, with the
  superuser password.
- Not offered in containers (update the image) or when the program's folder isn't writable.

## 1.29.0 — 2026-11-07

- **Google Analytics, opt-in**: each cactusdb server can have its own Measurement ID
  (☰ → ⚙ Settings, or `CACTUSDB_GA_ID`). People are asked once; nothing is loaded or sent
  until they say yes, and they can change it in Settings. Only names of functions and fixed
  values are sent (engine, format, tab), never data, SQL, names or addresses. When a proxy
  or firewall blocks Google, cactusdb works the same and stops trying. See
  GOOGLE_ANALYTICS.md.
- **Command-line runs are events**: every export, DDL export, backup and `--showtable` from
  the command line is recorded in the usage log (`source` = `cli`), and sent to Google
  Analytics with the Measurement Protocol when an API secret is set and *Send command-line
  runs* is on (waiting at most 2 seconds for Google).
- **Usage log housekeeping**: ☰ → ⚙ Settings shows how many events there are and deletes
  the events of a date range.
- **Move the connection database**: ☰ → 📁 Folder setup can move `cactus.conn.db` (and
  `cactus.key` next to it) to another folder or file, while cactusdb runs; the folder is
  created, the copy checked and the old files deleted. The new place is remembered in
  `cactus.conn.db.location` next to the program for the next start (`--conn-db` still wins).
- **↻ Refresh** next to Disconnect (and ⟳ above the object list): checks the connection with
  a fresh one, lists every table, view, procedure, trigger… again, and reloads what is open.

## 1.28.0 — 2026-11-07

- **Usage log**: every function used in cactusdb is recorded in the new `usage_events`
  table of `cactus.conn.db`, with the client's IP address, the session (first 8 characters,
  as in the log), a page id per browser tab, the connection and its engine.
  - `server` events: every API call (connect, open table, run query, export, backup,
    compare, save connection, …) with its result, duration and what it did.
  - `ui` events: tabs, menu items, buttons, sorting, check boxes, drop-downs and filters
    in the page, sent in batches. What is typed is never recorded, only which field.
  - cactusdb has no page to view it: open `cactus.conn.db` with any SQLite tool. The
    README has the columns and example queries.
- **GOOGLE_ANALYTICS.md**: the plan for Google Analytics (not built yet) and what to set
  up in Google Analytics first.

## 1.27.0 — 2026-11-07

- **Not connected**: the desert scene is busier. Four smaller cactuses (the logo again, some
  with a blossom on top) sway at their own pace, a dozen desert flowers in pink, orange,
  purple and yellow nod in the breeze, and three tumbleweeds of different sizes and speeds
  roll past. The signalling cactus and the mirage database are unchanged.

## 1.26.0 — 2026-11-07

- **Estimated table sizes**: when the database doesn't report a table's size (Firebird),
  the **MB** column now shows rows × row size, marked `≈`, instead of `?`. The row size is
  the sum of the columns' declared sizes: `varchar(20)` 20 bytes, `int` 4, `datetime` 8,
  `decimal(p,s)` p/2+1, …; text and blob columns, which have no declared size, count a
  nominal 256 and 1,024 bytes. The totals under the tabs add them up, marked `≈` too, and
  the tooltip says which sizes are estimated.

## 1.25.0 — 2026-11-07

- **Not connected**: the unplugged cable is replaced by the cactusdb logo in a small desert
  scene. Signals run up the cactus's circuit traces, the rings at their ends send out
  ripples towards a database that is only a shimmering mirage (with a **?**), and a
  tumbleweed rolls by. Works in light and dark mode; still with *reduce motion*.

## 1.24.0 — 2026-11-07

- **☰ → ⇄ Compare databases** (and a **Compare** tab): compares the structure (DDL), never
  the data, of a **master** database with any number of others: tables column by column
  (keys, indexes, foreign keys), views, procedures, functions, triggers, sequences, domains,
  events, packages.
  - Every object is shown per database as **missing**, **extra**, **≠ differs** or **✓ same**,
    coloured; *Differences only*, by type, by name.
  - Click one to see what differs (`column email missing`, `column name differs: …`) and
    the two definitions side by side, the differing lines highlighted.
  - **Script**: per database, the SQL that makes it match the master: drops (optional),
    `ALTER TABLE` for columns, keys and indexes, creates, and replaces changed views and
    routines. **Copy** or **⤓ .sql**. cactusdb never runs it.
  - Tested in the browser on MariaDB: after running the script on the other database,
    comparing again found every object the same.
- **Disconnecting clears the screen**: the tables, the query, the data and the definition go,
  and the main area shows an animated unplugged cable, *Not connected to any database* (also
  when the page opens).

## 1.23.0 — 2026-11-07

- **Logs is a tab** of the main page (and ☰ → 📜 Logs opens it), instead of a dialog:
  - **Live**: new lines appear at the top as they come in, highlighted.
  - **Crash log**, and a **Day** to view the log of any day kept.
  - **⤓ Download all (.zip)**: every log and crash log file, at the highest compression.
- **A new log file every day**: `cactusdb.log` is today's; earlier days become
  `cactusdb-YYYY-MM-DD.log` (and `cactusdb-crash-YYYY-MM-DD.log`), kept for 30 days.
- **The session in the log**: every request line and action says `session=` and the first
  8 characters of the session id (not all of it: it works like a password while it lasts).
- **Exports of saved queries get their own folder**:
  `<connection>/queries/<dd.mm.yyyy>/<query name>-<dd.mm.yyyy.hh.mm>.<ext>`, listed on the
  *Exported files* page as **Saved queries**.
- Fixed: **Download selected** failed for every file when one of them had been deleted or
  replaced meanwhile ("compress 179 file(s) FAILED: … no such file or directory"). The
  missing ones are now left out, and named.
- Checked on the server in the browser with 1.22.0: saving and deleting a query no longer
  blocks the connection.

## 1.22.0 — 2026-11-07

- Fixed: **deleting a saved query (or connection) on a server blocked cactusdb for about five
  minutes**, like the 403s fixed in 1.21.0: the same firewall or intrusion-prevention device
  blocks a computer from the port after an HTTP DELETE request. Tested on the server in the
  browser: connecting, opening and recounting tables, the Definition tab, saved queries
  (save, edit, run), exports, Export all, previews and downloads leave it alone; only the
  DELETE set it off. The web UI now deletes with POST (`…/delete`); the DELETE routes remain
  for scripts.
- **Export saved queries**: **⤓ Export…** on each saved query, and **⤓ Export all queries…**
  above the list, export the queries' data (all rows) as Excel, CSV, JSON, XML or all four.
- **ALL** next to the four *Export all tables* icons exports every table in all four formats.
- **☰ → 📜 Logs** shows cactusdb's log (the log file, or the lines since it started), with a
  filter, *Problems only*, and the crash log.
- Fixed: an Excel export failed when the query or table name started or ended with `'`, e.g. a
  saved query called `code <> ''` (Excel forbids it in a sheet name). `History` is renamed too.

## 1.21.0 — 2026-11-07

- Fixed: **on a server, tables, connecting and saving queries stopped working for about five
  minutes at a time**, while the same database always worked from a cactusdb on your own
  computer. Something between the browser and the server (a firewall or intrusion-prevention
  device) blocks a computer from cactusdb's port for about five minutes as soon as cactusdb
  answers **403**. It answers 403 to "this connection is protected: enter its password",
  which the page receives every time it opens a protected connection, and to a wrong
  connection password. During the block nothing on that port answers, not even open
  connections. Now the web UI receives every error as 200 with the real status in the
  `X-Cactusdb-Status` header, so those devices see nothing to block. Scripts and other
  clients still get the usual status codes.
- **Full table names**: long names wrap at `_` instead of being cut off.
- **The open table is highlighted** in the list and next to the tabs, like the active tab.
- **What's new** in *Check for update* is a button, readable in dark mode. The commands no
  longer show scroll bars: the copy button copies the whole command.

## 1.20.0 — 2026-11-06

- Fixed: **on a server, tables sometimes didn't load and cactusdb later stopped answering**,
  with an empty crash log. cactusdb wrote every request to the terminal it ran in and waited
  for it. When that terminal stopped reading (an SSH session over a dropped VPN, a paused
  terminal), every request hung after about a hundred lines, while the page itself still
  loaded. When SSH closed the dead session, its hangup signal stopped cactusdb without a
  trace. Now the terminal can never hold up a request (lines it doesn't take are dropped and
  counted), cactusdb keeps running when its terminal closes (SIGHUP, SIGPIPE), and a start on
  a port that's still in use names the cactusdb running there.
  The *No answer from cactusdb* message now mentions this case and `--runas background`.
- **Rows and MB of every table as soon as you connect**, from the database's statistics
  (instant, marked `≈`), in a Rows and an MB column. **⟳ # MB** counts every table exactly.
- **Sort the table list** by clicking **Name**, **Rows** or **MB** above it: a second click
  reverses the order (▲ ascending, ▼ descending).

## 1.19.0 — 2026-11-06

- **New logo**: a cactus drawn as two circuit traces.
- **Check for update**: a new **☰ → ⬆ Check for update** shows whether a newer cactusdb
  is out, and the command that downloads it for every system: the setup scripts for
  Linux/macOS and Windows, and one command per file (Linux, macOS and Windows, each for
  Intel/AMD and ARM). Each has a small copy button. The system cactusdb runs on is marked
  **this server**. The page checks when it opens and puts a dot on the menu button when an
  update is available. The log says so at startup too. The check reads the new
  [`VERSION`](VERSION) file on GitHub, from the browser when the server has no internet.
- Fixed: copying (a definition, a command) failed on a cactusdb opened as
  `http://<server>`, because the browser only allows the clipboard API on https and localhost.
- Messages now show above an open dialog instead of behind it.

## 1.18.0 — 2026-11-06

- **The password prompt says what you're about to do**:
  - **Connect to “…”** with a **Connect** button
  - **Edit “…”** with **Unlock to edit**
  - **Delete “…”?** with **Delete**

  A remembered password that no longer works is forgotten quietly, instead of opening
  the prompt with *wrong connection password* before you typed anything.
- **Disconnect when idle**: after 15 minutes without a click, key or scroll, cactusdb
  disconnects and says why. It never disconnects while a query, export, *Export all* or
  backup is running, and the time starts again when that finishes. The time is set in the
  new **☰ → ⚙ Settings** (0 = never) and saved on the server. The server closes sessions
  of closed pages after the same time (it used to wait 30 minutes).
- **Setup scripts**: `setup.sh` (Linux, macOS) and `setup.ps1` (Windows) download only
  the build for this computer, save it as `cactusdb` / `cactusdb.exe`, check that it runs,
  and update it when run again:
  `curl -fsSL https://raw.githubusercontent.com/albievan/cactusDB/main/setup.sh | sh` or
  `irm https://raw.githubusercontent.com/albievan/cactusDB/main/setup.ps1 | iex`.

## 1.17.0 — 2026-11-06

- Fixed: **connecting to a cactusdb on a server worked only sometimes.** cactusdb kept every
  session's database connections open until it stopped. Each closed or reloaded tab left
  its connections behind, and idle connections were cut by the database, a firewall or the
  VPN, so the next request on one failed. Now:
  - database connections idle for a minute are closed
  - sessions unused for 30 minutes are closed (not while a query or export runs)
  - closing the page ends its session
  - a connect that got no answer is retried once
  - the log records how long each connect took
- **New menu** at the bottom of the sidebar: **Connections**, **New connection**, **Folder
  setup** and **Drivers**. Folder setup and Drivers open in their own dialog.
- The connection form is no longer always shown: **New connection** or **Edit** opens it,
  and its new **Connect** button connects without saving.
- Each saved connection has a compact **▶** button to connect.
- While you're not connected, the sidebar lists your saved connections with **▶**, a **New
  connection** button and the export folder.

## 1.16.0 — 2026-11-05

- **Rows and size of every table**: the new **# MB** button next to the Tables tab shows
  each table's row count and size in MB (data and indexes), with totals for the
  database. Rows are counted exactly, four tables at a time, for up to 30 seconds;
  slower tables show the database's estimate, marked ≈. Works on MySQL, MariaDB,
  PostgreSQL, SQL Server and SQLite; Firebird shows row counts only.

## 1.15.0 — 2026-10-30

- Fixed: **cactusdb on a server could stop in the middle of "Export all"**, leaving the page
  with *No answer from cactusdb … doesn't answer now either*. Excel exports built each
  finished workbook in memory, and four tables export at once, so large tables could
  make the server run out of memory and the system killed cactusdb. Workbooks are now
  written straight to the file: four 400,000-row tables need 210 MB instead of 560 MB.
- An internal error while exporting a table now fails only that table, with a message,
  instead of stopping cactusdb.
- **Why did cactusdb stop?** When cactusdb starts after a run that didn't shut down, it
  says why, in its terminal and once on the page: *crashed* with the error (kept in
  `cactusdb-crash.log` next to the connection file), or *stopped without shutting down*,
  that is killed, most often for lack of memory, with how to check that.

## 1.14.1 — 2026-10-29

- **"Failed to fetch" explained.** When the browser gets no answer, the page now says what
  it was doing (e.g. running the query), the request, and after how long. It then checks
  cactusdb and tells you which case applies:
  - cactusdb is running, so the connection was cut on the way (firewall, proxy, VPN)
  - cactusdb doesn't answer (stopped, crashed or the network is down)
  - cactusdb was restarted meanwhile

  Requests that only read (running a query, loading a table) are retried once first.
- Fixed: using a cactusdb on another computer (e.g. a server) could fail with "Failed to
  fetch" while the same database worked from a local cactusdb. A firewall or VPN in
  between silently dropped idle connections, and the browser sent the next request into
  the dead one. cactusdb now closes idle connections after 20 seconds, before such
  devices do.
- An internal error inside cactusdb is now returned as an error message (details in the
  log) instead of cutting the connection.

## 1.14.0 — 2026-10-29

- **A password for every saved connection.** Saving a connection now asks for its own
  connection password. It's needed to connect, edit or delete the connection and to
  use its exported files. The connection's username, password and saved queries are
  encrypted with a key derived from it (Argon2id, AES-256-GCM), so `cactus.key` alone
  no longer reveals them. Wrong guesses are slowed down. Connections saved before stay
  usable and can be given a password with **Edit**. The command line never replaces a
  protected connection.
- **Saved queries per connection**: **💾 Save query** next to Run, with a name and a
  description; a **Saved queries** tab to run, edit or delete them. Only read-only
  queries can be saved. Stored in `cactus.conn.db`, encrypted with the connection's
  password.
- **Superuser password**: opens every connection, its saved queries and its exported
  files (🛡 in *Saved connections*). It is never stored or built into cactusdb: set it
  with `cactusdb --superuser set`, or once with `CACTUSDB_SUPERUSER_PASSWORD`
  (`.env.example`, deploy scripts).
- **Exported files of a protected connection** can be previewed, downloaded or deleted
  only with its connection password or the superuser password (🔒 on the *Exported
  files* page). Previews are requested by POST, so passwords never appear in URLs.
- **Sidebar:** only the database's objects stay in the sidebar. The connection form,
  saved connections, export folder and drivers are in the **☰ Connections** pop-up menu
  at the bottom.
- Fixed: two password prompts in a row from piped input (`--superuser set`) read only
  the first line.

## 1.13.2 — 2026-10-28

- Fixed: cactusdb in a container (`deploy.sh`, `deploy-container.sh`) couldn't reach
  databases on the computer running Docker. `localhost` there is the container itself,
  and `host.docker.internal` didn't resolve on every Docker setup. The scripts now
  start the container with `--add-host host.docker.internal:host-gateway`, so
  `host.docker.internal` always reaches the computer running Docker and the database
  containers that publish ports on it.
- A failed connection to `localhost` from inside a container now explains this and
  suggests `host.docker.internal` (Connect, Test connection and command line).
- Tested connections to all six databases (SQLite, MySQL, MariaDB, PostgreSQL, Firebird,
  SQL Server) both natively and from a container.

## 1.13.1 — 2026-10-28

- Fixed: in 1.13.0 the **DDL** button under *Objects* showed a long piece of garbled
  text instead of "DDL" (a slip while changing its tooltip). It shows "DDL" again.
- The version (e.g. `v1.13.0`) is shown under the cactusdb name in the top bar.

## 1.13.0 — 2026-10-28

- **Exports are sorted by connection**: every export, DDL script and backup goes to
  `<export folder>/<connection name>/<type>/`, e.g. `export/optimo-prod/json/`. Saved or
  named connections use their name (made safe for a folder name), unnamed ones
  `<host>-<database>` or the SQLite file name, the command line `cli-<host>`. Exports made
  before stay in `export/<type>/` and are still listed and downloadable.
- *Exported files* page: a **Connection** column (sortable) and a connection filter;
  type counts follow the chosen connection; a download of one connection's files is named
  after it.
- Fixed: `deploy.sh --docker dd` stopped with "DD_SQLITE_DIR … is not a folder" when
  that folder didn't exist yet, and only after building the image. The SQLite folder is
  now created like the export and connections folders, and every folder is checked
  before the build (a path that is a file is still refused). The same for
  `deploy-container.sh --sqlite-dir`.

## 1.12.3 — 2026-10-28

- Logo: the cactus is now solid white, without the curved database-disc lines across
  the trunk.

## 1.12.2 — 2026-10-28

- Logo: removed the coral flower (red dot); the icon is now just the white cactus and
  database cylinder on the green tile.

## 1.12.1 — 2026-10-28

- **New logo**: a modern, flat app-icon tile (emerald-to-teal gradient) with a white
  cactus whose trunk doubles as a database cylinder, plus a coral flower. It reads
  well from favicon size up and in light and dark themes. Used in the header, the browser
  tab, the page placeholders and the README.

## 1.12.0 — 2026-10-28

- *Exported files* page, better filters:
  - The **Type** buttons can be combined (for example CSV and JSON); **All** resets.
  - The **Name** search finds names containing the text in any case; with several
    words, a name must contain all of them. Matches are highlighted.
  - **Esc** clears the search, and a **Clear the filters** button appears when nothing
    matches.
  - The footer shows the size of the files shown.
  - Filters and the sort order are remembered in the browser.

## 1.11.0 — 2026-10-28

- **Overall progress bar** below the Run button while exporting. For *Export all
  tables* it shows the percentage, tables done, rows exported, elapsed time and an
  estimate of the time left. Single exports, DDL exports and backups show a moving bar
  with the elapsed time. Each ends with a summary that **Clear** removes.

## 1.10.0 — 2026-10-28

- **Preview** on the *Exported files* page (👁 after each checkbox): CSV, Excel (first
  sheet) and JSON exports as a table, XML, SQL and other text as text, and backups as
  their list of files plus the start of the SQL script. At most 200 rows or 256 KB.
  The preview can also download or delete the file.
- **Delete** (🗑 after each checkbox) and **Delete selected**: always asks for
  confirmation first, listing the files and their total size. Only files on the list can
  be deleted, and only by requests from the page itself.

## 1.9.0 — 2026-10-28

- **Exported files** page (a new tab): every file in the export folder (data exports,
  DDL scripts, backups) with its creation date and uncompressed size. Sort by file name,
  type, date or size; filter by type or name; select several files. **Download selected**
  first compresses them into one `.zip` at the highest compression level, then starts the
  download and shows how much smaller it got. Prepared downloads are removed after
  15 minutes or when cactusdb stops.

## 1.8.0 — 2026-10-27

- **Docker CE** in the deployment scripts: `deploy.sh --docker ce` deploys to Docker CE
  (Docker Engine) on a Linux server, either this machine or another one over SSH
  (`CE_HOST=user@server`). The image is built on the server for its CPU, the data
  folders are created there and owned by the SSH user, and `CE_INSTALL_DOCKER=yes`
  installs Docker CE first if it's missing (get.docker.com, systemd, docker group).
  `deploy-container.sh` gets the same with `--remote user@server` and `--install-docker`.
- `deploy.sh`: in the env file a later line now wins over an earlier one (the
  environment still wins over both); `--env none` ignores any `.env`.

## 1.7.0 — 2026-10-27

- **`deploy.sh`**: deploy cactusdb as a container on Docker (`--docker dd`), k3s
  (`--docker k3s`) or Kubernetes (`--docker k8s`) with `--install`, check it with
  `--status`, and remove it with `--uninstall` (data kept; `--purge` deletes the data
  volumes after asking). All settings are in an env file (`--env .env`).
  - k3s: the image is imported into k3s's containerd, locally or over SSH.
  - Kubernetes: the image is pushed to a registry, multi-architecture with `docker buildx`.
  - PVC or hostPath storage; NodePort, LoadBalancer or ClusterIP service; non-root,
    read-only root filesystem; passphrase as a Secret.
- **`.env.example`**: every deployment setting with its default and an explanation.
- The container image has no build steps any more, so an amd64 image builds on an arm64
  Mac (and the other way round) without emulation. Time-zone data is now built into
  cactusdb, so `TZ` works in minimal containers and on Windows.

## 1.6.0 — 2026-10-27

- Exports are sorted into a subfolder of the export folder per type: `json`, `csv`,
  `xlsx` (Excel), `xml`, `sql` for DDL scripts and `backup` for backups, e.g. `--exportto ./export --exportas json`
  writes to `./export/json/`. Applies to the command line and the web UI (single exports,
  *Export all tables* and DDL). Download links include the subfolder.
- Eye button to show the password while entering a **new** connection (the *+ New*
  form and the connection panel). It's not offered when editing or opening a saved
  connection, and the field is masked again whenever the form is closed or reused.
- **Export folder** section in the web UI: change where exports are saved. The folder is
  checked (full path, created if missing, writable) and saved in `cactus.conn.db`, so the
  web UI and command-line exports use it after a restart. `--exportto` still wins.
  Files exported to the previous folder stay downloadable.
- **`deploy-container.sh`** and a `Dockerfile`: run cactusdb in a Docker/Podman container
  on every address, with the port published and the export and saved-connections
  folders stored on the host (`up`, `down`, `restart`, `logs`, `status`).
- **Database backup**: the **Backup** button (and `--backup yes` on the command line)
  writes the whole database, every object and every row, as a restorable SQL script in a
  `.zip` compressed at the maximum level, with a Download link. SQLite backups also hold
  an exact copy of the database file. Sequences and identity columns continue where they
  were after a restore. Saved in the `backup` subfolder of the export folder.
- Fixed: the Firebird DDL export left out `GENERATED … AS IDENTITY` on identity columns.

## 1.5.0 — 2026-10-27

- The web UI now listens on **every network interface** (`0.0.0.0`) by default, so it
  can be opened from other workstations at `http://<ip address>:<port>`. The startup
  banner lists this computer's addresses. Use `--host 127.0.0.1` for the old
  this-computer-only behaviour.
- README: firewall steps for remote access and an updated security note.

## 1.4.2 — 2026-10-26

- A **Clear** button removes the export status once an export is finished (single
  export, *Export all tables* and DDL export).
- Fixed: a long connection name in the top bar (e.g. a long SQLite path) made the page
  wider than the window, pushing the buttons on the right off-screen.

## 1.4.1 — 2026-10-26

- **⏻ Shutdown** button in the web UI when cactusdb runs with `--runas background`: after
  confirming, cactusdb cancels running exports, closes all database connections and
  exits cleanly. Only JSON requests are accepted, so other websites can't trigger it.
- The *Export all tables* progress list uses the full height of the window, in several
  columns on wide screens, with a ✕ to close it.

## 1.4.0 — 2026-10-26

### Command line
- Several tables export **in parallel** (`--threads`, default 4), each with a live
  **progress bar** showing percentage, rows and time. Plain output when not on a terminal.
- A working command-line connection is **saved** as `cli-<host>` (password encrypted), so
  it's ready in the web UI. `--saveconn no` turns this off.
- `--exportddl all|table,…` writes the **DDL** to a `.sql` file.

### Web UI
- `--runas background` runs the web UI in the background, with a `cactusdb.pid` file;
  `--logfile` sets the **action log**, which records connections, queries, exports and
  every request (never passwords).
- **+ New** connection form with **Test connection**, which checks a connection
  (server version, number of tables) before it is saved. **Edit** uses the same form and
  can rename a connection while keeping its password.
- **Export all tables** icons (Excel, CSV, JSON, XML) under *Objects*, with a progress bar
  per table and download links.
- **DDL** button: the `CREATE` statements of every object in one `.sql` file.
- Animated data stream in the top bar, which speeds up while cactusdb is busy.

### DDL
- Firebird and SQL Server table definitions now include unique and check constraints,
  indexes and foreign keys; PostgreSQL table definitions now include indexes.
- DDL scripts add foreign keys after all tables and use each engine's statement
  separators, so they run unchanged in `isql`, `mysql`, `psql`, `sqlcmd` and `sqlite3`.

## 1.3.1 — 2026-10-26

- `--dbtable table1,table3,table88` exports several tables in one run, one file each.
  Every name is checked before anything is exported, and a table listed twice is exported once.

## 1.3.0 — 2026-10-26

### Command-line export
- Export tables without the browser:
  `cactusdb --dbtype mariadb --host 10.66.1.136 --dbport 3306 --user root --dbname optima --dbtable orders --exportas excel --exportto ./export`.
- `--dbtable` takes one table, a comma-separated list, or `all`; `--exportas` is `csv`,
  `json`, `xml` or `excel`.
- `--showtable all` lists the tables and views; `--showtable <table>` prints its definition.
- The password is prompted for without echo, or taken from `--dbpassword` or the
  `CACTUSDB_DBPASSWORD` environment variable.
- Exit status 0/1/2 (success / failure / bad options) for scripts.

### Web UI
- `--web yes` starts the web UI explicitly (still the default without `--dbtype`).
- With `--host 0.0.0.0` the startup banner lists this computer's IP addresses to browse to.

## 1.2.0 — 2026-10-26

### Security
- Saved usernames and passwords in `cactus.conn.db` are now **encrypted** with AES-256-GCM.
  The key is a random `cactus.key` next to the connection file, or is derived from the
  `CACTUSDB_PASSPHRASE` environment variable so that nothing secret is stored on disk.
- Connections saved by older versions are encrypted automatically on first start, and the
  file is compacted so no plain-text copy remains.
- Saved passwords are no longer sent to the browser. After **Edit**, leave the password
  blank to keep the stored one.
- New `--key-file` option.

## 1.1.0 — 2026-10-26

### New databases
- **Microsoft SQL Server** (2012 and newer, tested with 2022), including named instances.
- **PostgreSQL** (10 and newer, tested with 17), including materialized views.

### Object browser
- Browse views, stored procedures, functions, packages, triggers, generators/sequences,
  domains, exceptions, events and synonyms, depending on the database.
- A **Definition** tab shows each object's source code with syntax colouring, plus a
  Copy button. Tables and views show their `CREATE` statement.
- Generators/sequences show their current value without advancing them.

### Interface
- Sidebar sections fold open and closed, and fold away automatically after connecting
  so the object list gets the full height.
- Objects are split into per-type tabs (Tables, Views, Procedures, Generators…) with
  counts. The filter searches all tabs.

### Read-only protection
- Queries that advance a sequence or generator (`nextval()`, `GEN_ID()`,
  `NEXT VALUE FOR`) are refused, because rollbacks can't undo them.
- MySQL/MariaDB/PostgreSQL sessions are read-only at the database level. SQL Server
  queries run in a transaction that is always rolled back.

### Fixes
- Timestamps with a time zone keep their UTC offset.

## 1.0.0 — 2026-10-25

- First release: browse **SQLite**, **MySQL**, **MariaDB** and **Firebird** databases
  from the browser.
- Click a table to select all of its columns into a sortable grid, or run your own
  `SELECT` queries.
- Export to Excel, JSON, XML and CSV in the `--exportto` folder.
- Saved connections in `cactus.conn.db`.
- Strictly read-only, single self-contained binary for Linux, macOS and Windows, with all
  drivers built in.
