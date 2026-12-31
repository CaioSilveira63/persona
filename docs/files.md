# Files

The tree holds any file that supports your context, such as a floor plan beside the notes about a house, or a contract beside a project. Persona is not a drive: it has no folder sync, bulk import, sharing or Office previews.

## Use
- **Web page:** use the button in the sidebar or a folder's menu, drop a file on the tree or on a note, paste it, or type `/` in a note. Images show inside notes, PDFs open in the browser, and everything else is downloaded.
- **Terminal:** `persona put plan.png /house/` and `persona get /house/plan.png`. Replacing a file needs `--version`, as with notes.
- **Assistants:** `cat` on a PNG, JPEG, WebP or GIF of up to 5 MB shows them the image. For anything else they get the type, the size and a link that opens it after sign-in. Assistants without a terminal cannot add files.
- **Search:** `grep` reads notes, not files. Describe each file in a note, so it can be found: `![Floor plan, 2nd floor](/house/plan.png)`, `[Contract](/house/contract.pdf)`.

## Model
- A file has a path like a note. `ls`, `tree`, `find`, `mv`, `rm`, `history` and `restore` work on it, and moving it updates the links to it.
- Names are free, except that `.md` is always a note and `project.json` always a project.
- A file is replaced whole, never edited in place. `write` and `edit` are for notes.
- Previous versions and deleted files are kept for 90 days, and count towards the space used.

## Where the bytes are
- Path, type, size, hash and history are in the database. The bytes are in a bucket: a small interface (`internal/bucket`) with save, open, delete and list.
- The only bucket now is the `files` folder beside the database. Each file records its bucket, so an external one can be added without changing the tree, the notes or the tools.
- Bytes are named by their SHA-256 and never change. The same file stored twice takes space once.
- Saving writes the bytes first and the record second. A daily cleanup deletes bytes that no file or kept version uses.

## Limits and security
- 50 MB per file and 5 GB in total, unless you change them in **Settings**. Uploads are also refused when the disk is nearly full.
- Files are sent in pieces of 16 MB, as proxies refuse large requests.
- The type comes from the bytes, not the name. The browser only ever shows the images above and PDFs; everything else, HTML and SVG included, is a download.
- Every byte is behind the sign-in. There are no public or temporary links.
- The check that keeps vault values out of notes does not look inside files.
