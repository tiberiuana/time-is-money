## Git

Always prompt to commit at the end.

When prompted to use a git subtree, put it in /.trees. 

## Documents

Docs contain from the product/user side specifications, requirements, limitations, and from the engineering side architecture, implementation decisions and explanations. They typically should not contain a lot of code, or duplicate information that is already in a single place in code. Code should be self documenting, and contain relevant information for understanding it directly in comments.

The application's functionality is documented in /docs/spec.md. Update this file when prompted to implement functionality that is not described (new or changed features).

Implementation details and decisions are documented in /docs/implementation.md. Update this file to document making changes to the data model, significant architecture changes, or implementing significant decisions.

**Data Model**: The canonical data model (Pocketbase collections schema) is defined in /docs/implementation.md. Always consult this document before making database changes, and update it when modifying collections or fields.

# Pocketbase

When running the app (based on PocketBase), always pass the right options so it doesn't open a browser.

# Just

To build the project, run `just build`. It compiles templ templates and builds the executable.