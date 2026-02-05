# Time-is-Money (TiM) — Product Specification

TiM is a personal finance application for tracking what has happened with your money and forecasting what will happen next. It serves households and small groups who want a shared, real-time view of their finances without requiring accounting knowledge.

## Goals

1. **Record reality**: Track money flowing in and out of accounts, tagged as needed, so us4. budget expectations are regular expectations, they assert that's the balance at that point in time, to be used in account forecasts. no time range element.
ers always know where they stand.
2. **Forecast the future**: Model expected income and expenses so users can answer questions like "will there be enough in the account when rent is due, given that salary arrives two days later?"

## Glossary

| Term | Definition |
|---|---|
| **Team** | An isolated tenant (e.g. a household). Owns all accounts, entries, tags, and exchange rates. Users belong to one or more teams and switch between them; the UI fully reloads on switch. |
| **Account** | A container that holds units of one or more commodities (EUR, USD, AAPL, BTC, kWh, airline miles). Mirrors a real-world account — bank account, credit card, brokerage, crypto wallet, etc. |
| **Commodity** | Anything an account can hold units of. Currencies (EUR, USD), stocks (AAPL), crypto (BTC), or arbitrary units (kWh, airline miles). All treated uniformly. |
| **Journal** | The ledger of recorded facts — what actually happened. Contains **entries**. |
| **Expectations** | The set of anticipated future events. Contains **expectations**. Expectations remain in the expectations timeline even after their date passes; they do not auto-convert. |
| **Entry** | A timestamped record of something that happened. Every entry is one of the following kinds: Transaction, Balance Assertion, Exchange Rate, or Event. |
| **Expectation** | A timestamped record of something anticipated to happen. Every expectation is one of the same kinds as entries: Transaction, Balance Assertion, Exchange Rate, or Event. |
| **Tag** | A flat, user-defined label attached to entries for filtering, grouping, and querying. Tags can themselves be tagged (creating a DAG — no loops allowed), enabling flexible hierarchies without rigid category trees. |

## Entry Kinds

### Transaction

A movement of money in or out of an account.

Fields:
- **account** (required)
- **date** (required; time optional, defaults to end of day)
- **amount** (required; positive = money in, negative = money out)
- **commodity** (required; e.g. "EUR", "USD", "AAPL")
- **payee** (optional; the counterparty)
- **description** (optional; free text)
- **tags** (optional; zero or more)

A **transfer** is two linked transactions: one negative in the source account, one positive in the destination. The link is stored so the UI can display them as a single operation.

An account's balance in a given commodity is the sum of its transactions in that commodity, starting from the most recent balance assertion (if any).

### Balance Assertion

A snapshot declaring "account X holds exactly N units of commodity Y on date Z." These are the anchors of the system — all forecasting starts from the most recent assertion. Users are expected to record balance assertions regularly (e.g. each time they log in).

The system does **not** assume all transactions are recorded. If the computed balance (assertion + subsequent transactions) disagrees with a newer assertion, the UI shows a **visual warning**. No automatic adjustment is made; the user investigates the discrepancy.

Fields:
- **account** (required)
- **date** (required)
- **amount** (required)
- **commodity** (required)

### Exchange Rate

A price quote: "1 unit of commodity A = N units of commodity B, as of date Z." Exchange rates are global to the team (not per-account). Used for net-worth aggregation, dashboard reporting, and any cross-commodity calculations.

Fields:
- **date** (required)
- **from_commodity** (required)
- **to_commodity** (required)
- **rate** (required)

### Event

A non-financial marker on the timeline. Used to annotate when something external happened (started new job, went on vacation, moved apartments). Provides context when reviewing history.

Fields:
- **date** (required)
- **description** (required)
- **tags** (optional)

## Accounts

Accounts are generic containers. Every account has:

- **name** (e.g. "Chase Checking", "Fidelity Brokerage")
- **type** — cosmetic label: checking, savings, credit_card, loan, mortgage, investment, wallet, or custom. Does not drive behavior.
- **institution** (optional; e.g. "Chase", "Fidelity")
- **primary_currency** — the commodity used for display and reporting, even if the account holds multiple commodities (e.g. a brokerage reports in USD).
- **allowed_currencies** — validation guardrail. `null` means any commodity is accepted (brokerage). A single-element list (e.g. `["EUR"]`) enforces a simple single-currency account.
- **is_asset** — `true` for accounts that represent wealth (checking, savings, investment); `false` for accounts that represent debt (credit cards, loans). Used for net-worth calculations.

Accounts can have negative balances (credit cards, loans, overdrafts).

## Expectations

An expectation is something that hasn't happened yet (or has happened but hasn't been verified). Expectations have the same kinds as entries (Transaction, Balance Assertion, Exchange Rate, Event) and the same fields, plus:

- **status**: `pending` (future, no action needed yet), `overdue` (date has passed, not yet reconciled), `matched` (linked to a journal entry), `ignored` (user dismissed it).

### Recurring Expectations

An expectation can have a **recurrence rule** — standard calendar recurrence (e.g. monthly on the 15th, every two weeks, yearly on March 1). When a user creates a recurring expectation, the system generates individual expectations up to 12 months out, linked by a shared **series ID**. The user can later cancel all future occurrences in a series without affecting past ones.

### Reconciling Expectations

When an expectation's date passes and it has not been reconciled, the app highlights it as **overdue**. The user resolves it in one of three ways:

1. **Confirm as new entry**: Creates a new entry. Fields default to the expectation's values but can be edited before saving, to reflect what actually happened.
2. **Match to existing entry**: Links the expectation to an entry that already exists. The match dropdown shows only entries within ±1 month of the expectation's date. Matching is 1:1 — one expectation to one entry.
3. **Ignore**: Dismiss the expectation. It remains in history but no longer prompts action.

**Auto-matching**: When an entry is created (or already exists) that exactly matches an expectation — same date, same payee, same amount — the system automatically links them. No fuzzy matching.

## Forecasting

The app continuously projects account balances 12 months into the future, based on the most recent balance assertions and all pending/future expectations. This projection powers dashboard metrics and the timeline view.

## Multi-Currency and Net Worth

Each team has a **base currency** used for aggregated reporting (net worth, trends). Each account also has a **primary currency** for display.

Net worth is calculated by converting all account balances to the team's base currency using the most recent exchange rate entries. For stocks, the exchange rate is the market price. For forex, it's the currency rate. For exotic commodities, users provide their own rates.

## Interface

### Sidebar

A persistent sidebar shows all accounts, **grouped by institution**, sorted alphabetically within each group. Clicking an account filters the timeline to that account.

### Dashboard

Summary view showing at minimum:
- **Net worth** (all asset accounts minus all debt accounts, in team base currency)
- **Net worth trend** (over time)
- **Per-account trends**

More metrics will be added in future iterations.

### Timeline

A unified, chronological view of both entries and expectations. They are visually distinguished (different styling/icons/colors for entries vs. expectations). A filter at the top allows showing: all, entries only, or expectations only.

The timeline can be scoped to:
- All accounts (default)
- A single account (via sidebar click or filter)
- A subset of accounts (via filter)

### Detail Panel

Clicking an entry or expectation opens a detail panel (popup/modal) in **read-only mode**. An **Edit** button switches to edit mode, where all fields are editable.

For expectations, the panel additionally shows:
- The matched entry (if status is `matched`), or
- Action buttons: Confirm, Match to Existing, Ignore (if status is `overdue`).

### Real-Time Collaboration

Multiple users (typically two, e.g. a couple managing household finances) can view and edit simultaneously. Changes made by one user appear to others in real time. Conflict resolution: last write wins. No locking, no merge conflicts.

## Multi-Tenancy

Teams are fully isolated — separate accounts, entries, tags, exchange rates. A user can belong to multiple teams. Switching teams reloads the UI from scratch with the new team's data.

Team and user administration is handled outside the app (via the backend admin interface). The app itself has no permissions model — all team members can see and change everything within their team.

## Out of Scope (Future)

The following are explicitly deferred to future work:

- **Tag-based budgets**: Budget expectations tied to tag groups (e.g. "expect $500/month on #food"). Will be a separate epic.
- **Import/export**: CSV, OFX, bank statement import. Separate epic.
- **Automatic exchange rate fetching**: Market prices and forex rates are manually entered for now.
- **Permissions and roles**: All team members are equal for now.
