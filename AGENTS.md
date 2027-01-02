# AcornKeep agent instructions

AcornKeep is a private, self-hosted notebook for the scripts, scheduled jobs and settings people add to their computers. It helps them find what they set up, remember why, and rebuild it later.

Read `docs/PLAN.md` before development. These rules apply to every change. If the plan and this file conflict, follow this file and report the conflict.

## Product rules

1. AcornKeep never runs, installs or deploys anything a user stores. Stored code is text.
2. The web app never connects to other computers. It never opens the file paths written in an entry.
3. The scan command is read-only. It never runs the scripts it finds, and it never sends data over the network.
4. Saving needs only a title and some content. Everything else is optional.
5. Never change stored text silently. Keep whitespace, line endings and the user's own wording.
6. Users can always get their data out.
7. No telemetry, cloud service, AI service or external assets at runtime.

AcornKeep is not a wiki, password manager, monitoring tool, server inventory or deployment tool. Do not add features from the plan's "Later" list without owner approval.

## Security

Keep security in proportion to a private notebook.

- Require login for every page, search, download and export, except setup, login and the health check.
- Hash passwords with Argon2id or bcrypt. Use random session tokens, HttpOnly and SameSite cookies, CSRF protection and basic login rate limiting. Use Secure cookies over HTTPS.
- Treat stored text, scan files and backups as untrusted. Escape HTML, sanitize Markdown, use parameterized SQL and limit upload sizes.
- Never log passwords, tokens, notes or file contents.
- Before adding another security control, name the realistic attack it stops. Leave it out if the benefit does not justify the extra step.

## Interface

- Design for someone who copied a command from a tutorial and wants to remember how they made it work.
- Put reading, searching and copying first. Use a top navigation bar, a shelf of machine drawings with the selected machine’s entries below it and a clear detail page. Keep Entries, Archive and Scan together with their icons. Separate New Entry from navigation. On phones, keep the brand, theme switch and Sign out in one row. Put Archive and the view switch in Machine options. Keep Add note and Edit within reach on active entries. Reserve creation, scanning, artwork and archive management for computers. Preserve work when switching sections. Keep line numbers outside copied or downloaded text. Use the AcornKeep website palette in web/app.css for both themes.
- Use the bundled web/art.svg drawings for machines, jobs, acorns and the squirrel. Show the squirrel only on setup, sign-in, an empty notebook and a search with no matches. Drawings never show machine status. Keep machine names and exact counts available as text.
- Avoid hero sections, statistics, nested cards, gradients, glows, decorative badges and needless animation.
- Support light and dark themes, keyboard use, visible focus and phone widths.
- No placeholder buttons, fake results or unfinished features in the interface.

## Writing

- Use short, plain sentences. Name the action on the button: New Entry, Save, Copy, Download, Export.
- Explain a technical term the first time it is needed.
- Say what failed and what to do next.
- No em dashes, decorative emojis, marketing language or helper text that repeats the label.
- These rules cover text AcornKeep writes. Never edit the user's text to match them.

| Avoid | Use |
| --- | --- |
| Your knowledge journey starts here. | No entries yet. |
| Something went wrong. | The title is missing. Enter a title and try again. |
| Successfully initiated export. | Export ready. |

## Workflow

- Work on one milestone at a time. Finish and test it before starting the next.
- Add tests for each behavior change. Report what passed, what failed and what was not tested.
- Look at the rendered pages at desktop and phone widths in both themes before calling UI work done.
- Use fictional data in tests, screenshots and docs. Never commit credentials or real configuration files.
- Do not claim support for a distribution or platform that has not been tested.
- Do not run the scan on a real server, publish a release, deploy, change DNS or force-push without owner approval.
- Keep the README, changelog and docs current.
