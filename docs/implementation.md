# Time-is-Money Implementation Details

- Golang.
- Pocketbase as a framework, with any custom views written in Go.
- SQLite database, with Pocketbase migrations.
- Server-side views. Keep JavaScript at a minimum.
- Alpine.js for mandatory frontend behavior. 
- Application should be distributed as a single executable
- [Tabler](https://github.com/tabler/tabler) for frontend components.
- [Tabler Icons](https://github.com/tabler/tabler-icons) for icons.
- Distribute frontend resources (styles, scripts, fonts) with the app, don't load anything from CDNs.
- Use Pocketbase SSE for real time updates.
- Use `just` for project commands, in a `justfile`.