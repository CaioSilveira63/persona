# Web UI

Svelte 5 with its own styles (`web/src/app.css` holds the colors and shared classes, `web/src/ui` the shared parts), built by Vite and embedded in the Go binary. Text in English. The rest of the design is in [design.md](design.md).

## Screens
- Sidebar: Projects, Vault, name filter, the file tree, Settings. On a phone it is the home view and each screen has a Back button.
- Projects (`/projects`, where `/` leads except on a phone): a cover for each active project, last changed first. Each ring is an open task, a thick one is high priority.
- Project (`/p/<folder>`): description, status, now, open tasks, decisions, repos and dev locations. Empty sections are left out, as in `project show`. Read only: agents change projects through the commands.
- Stored file: the image, or its size and date; open (PDF), download, replace. Files are added from the sidebar, a folder's menu, by dropping them on the tree or a note, by pasting, or with `/` in a note, and go beside that note.
- File: the rich editor. Saves by itself; a change made elsewhere stops the save and asks to reload.
- Vault: one list with descriptions; show, copy, add, replace, delete. `/reveal/<name>` highlights one entry.
- Settings: the MCP link with a copy button and steps for Claude, ChatGPT, Claude Code and Codex (access key for apps without sign-in); agents and CLIs, and signed-in devices (last use, disconnect); files (space used, limits); backup (full or by parts, restore); change password, export, sign out.
- Sign-in for apps (`/oauth/authorize`): opened by an app adding the link; asks the connection name, username and password.

## Tabs and panes
- The code is in `web/src/panes`: `work.svelte.js` holds the open tabs and panes, and the address follows the active tab. They are kept in the browser's local storage until sign-out.
- A click opens a preview tab (italic), which the next click replaces; editing the note, a double click or moving the tab keeps it. Cmd or Ctrl and a click, or "Open to the side" in the file menu, opens in another pane.
- A tab can be dragged to another place, another pane, or the edge of a pane to split it. Panes sit side by side when each gets 440px, else one above the other, two at most. Dragging the gap resizes them.
- One thing is open only once: opening it again shows its tab. Two editors on one file would refuse each other's saves.
- Every screen lives in one grid, so a tab keeps its scroll and undo when it moves. Screens adapt to the width of their pane with container queries (`view`).
- A phone has no tabs or panes.

## Choices
- A photo over 2 MB is made smaller before it is sent (2560 pixels at most), which drops its location. HEIC becomes JPEG where the browser can read it.
- Names are shown as they are, `.md` included.
- Folder menu: new note, folder, add files, rename, move, copy link and path, history (deleted files included), delete. File menu: open, rename, move, duplicate, copy link and path, download, history, delete.
- Links are `[title](/path.md)`; type `@` to insert one. `mv`, from any client, rewrites them.
- Notes, Vault and Settings share one centered column (`--column`); a project is wider, and the covers stop at 100rem. Every page starts with the same air above it (`--top`).
- With a mouse, each block of a note (list items too) shows + and a grip in the margin: + adds a line below with the menu open, the grip drags the block. Without a mouse, an Add block button does the first.
- `/` inserts text, headings, lists, quote, code and divider; in a list, another kind of block leaves the list. Selecting text shows bold, italic, strikethrough, code and link.
- Each project has one of five colors, derived from its path and spread so that they repeat as little as possible. Adding or removing a project can change another one's color. Files inside a project are selected in its color.
- A paused or done project is not on the Projects screen; its folder in the sidebar opens it.
- Clicking a project's name opens its home and its folder; the arrow only expands or collapses.
- `GET /api/web/tree` lists files and projects in one answer, with the revision of the tree. With `?since=<rev>` it answers 204 when nothing changed, which is what happens each time the window gets the focus. A `project.json` that cannot be read is listed with its error.
- Most of the JavaScript is the editor, loaded when the first note opens. The build stores text files compressed, and the server sends them as they are.
- Fonts: Stack Sans Notch for titles, Stack Sans Text (one variable file) for the rest, bundled. Icons are drawn in `web/src/ui/icons.js`.
- Editor: Milkdown (headless), which keeps markdown as the stored form. Opening a file never rewrites it; editing one may normalize its formatting (list bullets, spacing).
