# Time-is-Money Implementation Details

## Technology Stack

- **Backend**: Go with Pocketbase as the framework
- **Database**: SQLite via Pocketbase migrations
- **Frontend**: Server-side rendered HTML using [templ](https://templ.guide/) with minimal JavaScript
- **Interactivity**: Alpine.js for UI behavior
- **Styling**: Tabler UI framework with Tabler Icons
- **Real-time**: Pocketbase SSE subscriptions
- **Build**: `just` command runner via `justfile`
- **Distribution**: Single executable with embedded assets

---

## Architecture Overview

Single executable containing:

- **Embedded Assets**: Tabler CSS/JS, Alpine.js, Tabler Icons (SVG sprites)
- **Go HTTP Handlers** (templ): Page handlers, HTMX partial handlers, form submission handlers
- **Pocketbase Core**: Collections (data model), authentication (email/password), real-time SSE subscriptions, record hooks (validation, side effects), admin UI
- **SQLite Database**: Managed by Pocketbase

---

## Data Model (Pocketbase Collections)

### Monetary Value Storage

All monetary amounts are stored as `uint64` representing the smallest useful unit:
- EUR/USD: cents (2 decimal places) → $10.99 stored as `1099`
- BTC: satoshis (8 decimal places) → 0.00000001 BTC stored as `1`
- Custom commodities: default to 2 decimal places

Commodity codes (e.g., "EUR", "USD", "BTC") are stored as plain strings throughout the system (in entries, accounts, teams). The `commodities` collection provides **optional** extended definitions for commodities that need custom configuration (decimals, display name, etc.).

### Collections Schema

#### `users` (extends Pocketbase auth)

Standard Pocketbase users collection with email/password authentication.

| Field | Type | Notes |
|-------|------|-------|
| email | email | Required, unique |
| password | password | Min 8 characters |
| name | text | Display name |
| avatar | file | Optional profile image |

#### `teams`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| name | text | Required |
| base_currency | text | a commodity code, required |
| timezone | text | IANA timezone (e.g., "Europe/Berlin") |
| created | datetime | Auto |
| updated | datetime | Auto |

#### `team_members`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| user | relation | → users, required |
| role | select | "owner", "member" (for future use, all equal now) |
| created | datetime | Auto |

**Unique constraint**: (team, user)

#### `team_invitations`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| token | text | Unique, random 32-char string for invite links |
| email | text | Optional, for email-specific invites |
| expires_at | datetime | Required |
| used_at | datetime | Null until used |
| used_by | relation | → users, null until used |
| created_by | relation | → users, required |
| created | datetime | Auto |

#### `commodities`

Optional extended definitions for commodities. Commodities without a definition default to currency behavior (2 decimals, code as name).

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, **nullable** (null = system-wide commodity) |
| code | text | Required (e.g., "EUR", "AAPL", "BTC") |
| name | text | Display name (e.g., "Euro", "Apple Inc.") |
| symbol | text | Optional (e.g., "€", "$") |
| decimals | number | Default 2, range 0-8 |
| type | select | "currency", "stock", "crypto", "other" |
| created | datetime | Auto |

**Unique constraint**: (team, code) - where team can be null

**Visibility rules**:
- System commodities (team = null): visible to all teams, managed by admins
- Team commodities (team = X): visible only to team X
- A team cannot create a commodity with a code that already exists as a system commodity

**Examples of system commodities**: BTC (8 decimals, "Bitcoin"), ETH (18 decimals, "Ethereum")

**Commodity resolution**: When displaying or calculating with a commodity code:
1. Look up in commodities table (system first, then team-specific)
2. If not found, treat as default currency (2 decimals, code as name, type "currency")

#### `accounts`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| name | text | Required |
| type | select | "checking", "savings", "credit_card", "loan", "mortgage", "investment", "wallet", "custom" |
| institution | text | Optional |
| primary_currency | text | Commodity code (e.g., "EUR"), required |
| allowed_currencies | text[] | Commodity codes, null = any allowed |
| is_asset | bool | Default true |
| is_archived | bool | Default false |
| sort_order | number | For manual ordering |
| created | datetime | Auto |
| updated | datetime | Auto |

#### `tags`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| name | text | Required |
| color | text | Hex color code |
| parent_tags | relation[] | → tags, for DAG hierarchy |
| created | datetime | Auto |

**Unique constraint**: (team, name)

**Validation hook**: Prevent cycles in parent_tags (DAG enforcement).

#### `entries`

A unified table for both actual entries and expectations. Expectations have `is_expectation = true` and use additional fields for tracking status and recurrence.

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| is_expectation | bool | Default false. True for expected/planned entries |
| kind | select | "transaction", "balance_assertion", "exchange_rate", "event" |
| date | datetime | Required, stored in team timezone |
| account | relation | → accounts, required for transaction/balance_assertion |
| amount | number | uint64, required for transaction/balance_assertion/exchange_rate |
| commodity | text | Commodity code, required for transaction/balance_assertion |
| from_commodity | text | Commodity code, for exchange_rate |
| to_commodity | text | Commodity code, for exchange_rate |
| rate | number | uint64, for exchange_rate (to_commodity per 1 from_commodity) |
| payee | text | Optional, for transactions |
| description | text | Optional |
| tags | relation[] | → tags |
| linked_entry | relation | → entries, for transfer pairs |
| matched_entry | relation | → entries, links expectation ↔ actual entry |
| status | select | "pending", "matched", "ignored" (only for expectations). "Overdue" is computed at render time by checking if status="pending" and date < now |
| series_id | text | Groups recurring expectations |
| recurrence_rule | text | RRULE string (RFC 5545) |
| recurrence_end | datetime | When to stop generating |
| created_by | relation | → users |
| created | datetime | Auto |
| updated | datetime | Auto |

**Indexes**:
- (team, date) for timeline queries
- (team, account, date) for account views
- (team, account, commodity, date) for balance calculations
- (team, is_expectation, status) for filtering expectations by status
- (series_id) for recurring series operations

---

## Authentication

### Email/Password Authentication

Use Pocketbase's built-in auth.

### Session Handling

- Pocketbase manages sessions via `pb_auth` cookie
- All page handlers check authentication first
- Unauthenticated requests redirect to `/login`
- Session token refreshed automatically by Pocketbase JS SDK

### Middleware Pattern

```go
func requireAuth(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        record, _ := c.Get(apis.ContextAuthRecordKey).(*models.Record)
        if record == nil {
            return c.Redirect(302, "/login")
        }
        return next(c)
    }
}

func requireTeam(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Check team membership from session/cookie
        teamID := getActiveTeam(c)
        if teamID == "" {
            return c.Redirect(302, "/teams")
        }
        // Verify membership
        // ...
        return next(c)
    }
}
```

---

## Team Invitations

### Invite Link Flow

1. Team owner generates invite link: `POST /api/teams/{id}/invitations`
2. System creates `team_invitations` record with random token
3. Link format: `https://app.example.com/join/{token}`
4. Recipient visits link → shown team name, prompted to sign up/login
5. On auth, user added to team, invitation marked used

### Email Invitation Flow

1. Team owner enters email: `POST /api/teams/{id}/invitations` with email field
2. System creates invitation record with email restriction
3. Email sent via Pocketbase mailer (configure SMTP)
4. Recipient clicks link → must use matching email to join

### Invitation Validation

```go
func validateInvitation(token string, userEmail string) (*Invitation, error) {
    inv, err := app.Dao().FindFirstRecordByData("team_invitations", "token", token)
    if err != nil {
        return nil, ErrInvitationNotFound
    }

    if inv.GetDateTime("used_at").Time().After(time.Time{}) {
        return nil, ErrInvitationAlreadyUsed
    }

    if inv.GetDateTime("expires_at").Time().Before(time.Now()) {
        return nil, ErrInvitationExpired
    }

    // If email-specific, validate match
    if invEmail := inv.GetString("email"); invEmail != "" && invEmail != userEmail {
        return nil, ErrEmailMismatch
    }

    return inv, nil
}
```

---

## Date and Timezone Handling

### Team Timezone Model

- Each team has a configured timezone (IANA format: "Europe/Berlin", "America/New_York")
- All dates entered and displayed in team timezone
- Database stores dates as timezone-aware timestamps
- No per-user timezone conversion

### Implementation

```go
// Get team timezone
func getTeamLocation(team *models.Record) *time.Location {
    tz := team.GetString("timezone")
    loc, err := time.LoadLocation(tz)
    if err != nil {
        return time.UTC
    }
    return loc
}

// Parse user input in team timezone
func parseDate(input string, team *models.Record) (time.Time, error) {
    loc := getTeamLocation(team)
    return time.ParseInLocation("2006-01-02", input, loc)
}

// Format for display
func formatDate(t time.Time, team *models.Record) string {
    loc := getTeamLocation(team)
    return t.In(loc).Format("2006-01-02 15:04")
}
```

### Date-Only Entries

For entries without time (most cases):
- Store as midnight in team timezone
- Default to 23:59:59 for ordering (end of day semantics per spec)

---

## Monetary Calculations

### Commodity Map

Load a combined map of system and team commodities for use throughout the application:

```go
// Commodity holds resolved commodity information
type Commodity struct {
    Code     string
    Name     string
    Symbol   string
    Decimals uint8
    Type     string // "currency", "stock", "crypto", "other"
}

// DefaultCommodity returns fallback for unknown codes
func DefaultCommodity(code string) Commodity {
    return Commodity{
        Code:     code,
        Name:     code,
        Symbol:   code,
        Decimals: 2,
        Type:     "currency",
    }
}

// LoadCommodityMap loads system + team commodities into a map
func LoadCommodityMap(app *pocketbase.PocketBase, teamID string) (map[string]Commodity, error) {
    result := make(map[string]Commodity)

    // Load system commodities (team = null)
    systemRecords, err := app.Dao().FindRecordsByExpr("commodities",
        dbx.HashExp{"team": nil},
    )
    if err != nil {
        return nil, err
    }
    for _, r := range systemRecords {
        result[r.GetString("code")] = commodityFromRecord(r)
    }

    // Load team commodities (override system if same code - but validation prevents this)
    if teamID != "" {
        teamRecords, err := app.Dao().FindRecordsByExpr("commodities",
            dbx.HashExp{"team": teamID},
        )
        if err != nil {
            return nil, err
        }
        for _, r := range teamRecords {
            result[r.GetString("code")] = commodityFromRecord(r)
        }
    }

    return result, nil
}

// GetCommodity returns commodity info, falling back to default if not found
func GetCommodity(commodityMap map[string]Commodity, code string) Commodity {
    if c, ok := commodityMap[code]; ok {
        return c
    }
    return DefaultCommodity(code)
}
```

### Storage Format

Amounts are stored as `int64` (signed) in the smallest unit. Signed is required to support negative transaction amounts (debits, expenses). The `amount` and `rate` fields in the database are stored as numbers; sign conveys direction.

```go
type Amount struct {
    Value    int64  // Smallest unit, signed to support negative amounts
    Decimals int    // From commodity
    Code     string // Commodity code (e.g., "EUR", "BTC")
    Symbol   string // Display symbol (e.g., "€", "₿")
}

// Convert from user input
func ParseAmount(s string, decimals int) (int64, error) {
    // "10.99" with decimals=2 → 1099
    // "-50.25" with decimals=2 → -5025
}

// Convert for display
func FormatAmount(value int64, decimals int) string {
    // 1099 with decimals=2 → "10.99"
    // -5025 with decimals=2 → "-50.25"
}
```

### Balance Calculation Algorithm

```go
func CalculateBalance(account, commodity string, asOfDate time.Time) (int64, error) {
    // 1. Find most recent balance assertion before asOfDate
    assertion := findLatestAssertion(account, commodity, asOfDate)

    var balance int64
    var startDate time.Time

    if assertion != nil {
        balance = assertion.Amount
        startDate = assertion.Date
    } else {
        balance = 0
        startDate = time.Time{} // Beginning of time
    }

    // 2. Sum all transactions between assertion and asOfDate
    transactions := findTransactions(account, commodity, startDate, asOfDate)
    for _, tx := range transactions {
        balance += tx.Amount // Amount can be negative
    }

    return balance, nil
}
```

### Discrepancy Detection

```go
func CheckDiscrepancy(account, commodity string, assertion *Entry) *Discrepancy {
    // Calculate what balance should be based on previous data
    computed := CalculateBalance(account, commodity, assertion.Date.Add(-time.Second))

    if computed != assertion.Amount {
        return &Discrepancy{
            Expected:  computed,
            Asserted:  assertion.Amount,
            Difference: assertion.Amount - computed,
        }
    }
    return nil
}
```

---

## Recurring Expectations

### RRULE Processing

Use a Go RRULE library (e.g., `github.com/teambition/rrule-go`).

```go
import "github.com/teambition/rrule-go"

func GenerateOccurrences(rule string, start time.Time, end time.Time) ([]time.Time, error) {
    r, err := rrule.StrToRRule(rule)
    if err != nil {
        return nil, err
    }
    r.DTStart(start)
    return r.Between(start, end, true), nil
}
```

### Expectation Generation

When creating a recurring expectation:

```go
func CreateRecurringExpectation(template *Expectation, rrule string, endDate *time.Time) error {
    // Determine generation horizon
    horizon := time.Now().AddDate(2, 0, 0) // 2 years default
    if endDate != nil && endDate.Before(horizon) {
        horizon = *endDate
    }

    // Generate series ID
    seriesID := uuid.New().String()

    // Generate occurrences
    occurrences, err := GenerateOccurrences(rrule, template.Date, horizon)
    if err != nil {
        return err
    }

    // Create individual expectation entries
    for _, date := range occurrences {
        exp := template.Clone()
        exp.ID = uuid.New().String()
        exp.Date = date
        exp.Set("is_expectation", true)
        exp.Set("series_id", seriesID)
        exp.Set("recurrence_rule", rrule)
        exp.Set("recurrence_end", endDate)
        exp.Set("status", "pending")

        if err := app.Dao().SaveRecord(exp); err != nil {
            return err
        }
    }

    return nil
}
```

### Series Operations

```go
// Cancel all future occurrences in a series
func CancelFutureOccurrences(seriesID string, afterDate time.Time) error {
    records, err := app.Dao().FindRecordsByExpr("entries",
        dbx.And(
            dbx.HashExp{"is_expectation": true},
            dbx.HashExp{"series_id": seriesID},
            dbx.NewExp("date > {:date}", dbx.Params{"date": afterDate}),
            dbx.HashExp{"status": "pending"},
        ),
    )
    if err != nil {
        return err
    }

    for _, r := range records {
        if err := app.Dao().DeleteRecord(r); err != nil {
            return err
        }
    }
    return nil
}
```

---

## Real-Time Updates (SSE)

### Client-Side Setup

```javascript
// Alpine.js component
document.addEventListener('alpine:init', () => {
    Alpine.data('realtimeTimeline', () => ({
        init() {
            const pb = new PocketBase('/');

            pb.collection('entries').subscribe('*', (e) => {
                if (e.action === 'create') {
                    this.addEntry(e.record);
                } else if (e.action === 'update') {
                    this.updateEntry(e.record);
                } else if (e.action === 'delete') {
                    this.removeEntry(e.record.id);
                }
            });

            // Subscribe to the same entries collection - filter by is_expectation client-side
            // or use separate subscription filters if needed
        },

        addEntry(record) {
            // Use HTMX to fetch rendered HTML for new entry
            htmx.ajax('GET', `/partials/entry/${record.id}`, {
                target: '#timeline',
                swap: 'afterbegin'
            });
        }
    }));
});
```

### Server-Side Collection Rules

Configure Pocketbase collection rules for real-time access:

```go
// entries collection rules
collection.ListRule = types.Pointer("team.team_members_via_team.user.id = @request.auth.id")
collection.ViewRule = types.Pointer("team.team_members_via_team.user.id = @request.auth.id")
```

---

## Frontend Structure

### Templating with templ

Templates use [templ](https://templ.guide/), a Go templating library that provides type-safe, compiled templates as Go code.

**Why templ over html/template:**
- **Type safety**: Template data is passed via typed structs, catching errors at compile time
- **IDE support**: Full autocomplete, go-to-definition, and refactoring support
- **Performance**: Templates compile to Go code, no runtime parsing
- **Composability**: Templates are functions that can be composed and tested like regular Go code

**Template organization:**
- `internal/templates/*.templ` - templ source files
- `internal/templates/*_templ.go` - generated Go code (via `templ generate`)

**Build process:**
```bash
templ generate        # Generate Go code from .templ files
go build              # Build the application
```

### Layout Structure

Three layout components provide consistent page structure:

1. **LayoutAuth** - Centered layout for unauthenticated pages (login, register, team selection)
2. **Layout** - Basic layout with top navigation (legacy/test pages)
3. **LayoutApp** - Full app layout with sidebar navigation (dashboard, commodities, etc.)

Each page template composes with a layout:

```go
templ Dashboard(data DashboardData) {
    @LayoutApp(data.LayoutAppData) {
        // Page content here
    }
}
```

Handlers render templates to HTML strings:

```go
html, err := templates.Render(templates.Dashboard(data))
return e.HTML(http.StatusOK, html)
```

### Page Templates

    <script src="/assets/js/tabler.min.js"></script>
    <script src="/assets/js/app.js"></script>
</body>
</html>
```

### Alpine.js Patterns

```html
<!-- Timeline filter -->
<div x-data="{ filter: 'all' }">
    <div class="btn-group">
        <button @click="filter = 'all'" :class="{ 'active': filter === 'all' }">All</button>
        <button @click="filter = 'entries'" :class="{ 'active': filter === 'entries' }">Entries</button>
        <button @click="filter = 'expected'" :class="{ 'active': filter === 'expected' }">Expected</button>
    </div>

    <div class="timeline">
        <template x-for="item in items">
            <div x-show="filter === 'all' || filter === item.type">
                <!-- Entry/expectation row -->
            </div>
        </template>
    </div>
</div>
```

---

## Routes and Handlers

### Page Routes

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| GET | `/` | redirectToDashboard | Redirect to dashboard |
| GET | `/login` | showLogin | Login page |
| POST | `/login` | handleLogin | Process login |
| GET | `/register` | showRegister | Registration page |
| POST | `/register` | handleRegister | Process registration |
| GET | `/logout` | handleLogout | Clear session, redirect |
| GET | `/dashboard` | showDashboard | Main dashboard |
| GET | `/timeline` | showTimeline | Full timeline view |
| GET | `/accounts/:id` | showAccount | Single account view |
| GET | `/settings` | showSettings | Team/user settings |
| GET | `/join/:token` | showJoinTeam | Team invitation page |
| POST | `/join/:token` | handleJoinTeam | Process invitation |

### API/Partial Routes

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| GET | `/partials/entry/:id` | partialEntry | Entry HTML fragment (works for both actual and expectations) |
| GET | `/partials/timeline` | partialTimeline | Timeline fragment (with filters) |
| POST | `/entries` | createEntry | Create entry (set is_expectation=true for expectations) |
| PUT | `/entries/:id` | updateEntry | Update entry |
| DELETE | `/entries/:id` | deleteEntry | Delete entry |
| POST | `/entries/:id/confirm` | confirmEntry | Convert expectation to actual entry |
| POST | `/entries/:id/match` | matchEntry | Match expectation to existing entry |
| POST | `/entries/:id/ignore` | ignoreEntry | Dismiss expectation |
| POST | `/accounts` | createAccount | Create account |
| PUT | `/accounts/:id` | updateAccount | Update account |
| GET | `/api/balance/:account/:commodity` | getBalance | Calculate balance |
| GET | `/api/forecast/:account` | getForecast | 12-month projection |

---

## Forecasting Engine

### Balance Projection

```go
type BalancePoint struct {
    Date    time.Time
    Balance int64
    IsActual bool // true for actual entries (is_expectation=false), false for expectations
}

func ProjectBalance(account, commodity string, months int) ([]BalancePoint, error) {
    endDate := time.Now().AddDate(0, months, 0)

    // Start with current balance
    currentBalance := CalculateBalance(account, commodity, time.Now())
    points := []BalancePoint{{
        Date:     time.Now(),
        Balance:  currentBalance,
        IsActual: true,
    }}

    // Get pending expectations (entries with is_expectation=true and status="pending")
    expectations := findEntries(account, commodity, time.Now(), endDate, true, "pending")

    balance := currentBalance
    for _, exp := range expectations {
        balance += exp.Amount
        points = append(points, BalancePoint{
            Date:     exp.Date,
            Balance:  balance,
            IsActual: false,
        })
    }

    return points, nil
}
```

### Net Worth Calculation

```go
func CalculateNetWorth(team *models.Record) (int64, error) {
    baseCurrency := team.GetString("base_currency")
    accounts := findTeamAccounts(team.Id)

    var netWorth int64
    for _, account := range accounts {
        balances := getAllCommodityBalances(account.Id)

        for commodity, balance := range balances {
            if commodity == baseCurrency {
                if account.GetBool("is_asset") {
                    netWorth += balance
                } else {
                    netWorth -= balance
                }
            } else {
                // Convert using latest exchange rate
                rate := getLatestExchangeRate(commodity, baseCurrency)
                converted := convertAmount(balance, rate)
                if account.GetBool("is_asset") {
                    netWorth += converted
                } else {
                    netWorth -= converted
                }
            }
        }
    }

    return netWorth, nil
}
```

---

## Auto-Matching Logic

```go
func TryAutoMatch(entry *Entry) (*Entry, error) {
    // Find expectation entries within matching window
    windowStart := entry.Date.Add(-24 * time.Hour * 30) // -1 month
    windowEnd := entry.Date.Add(24 * time.Hour * 30)    // +1 month

    candidates := findEntries(
        entry.Account,
        entry.Commodity,
        windowStart,
        windowEnd,
        true, // is_expectation = true
        "pending", "overdue",
    )

    for _, exp := range candidates {
        // Exact match: same date, payee, and amount
        if exp.Date.Equal(entry.Date) &&
           exp.Payee == entry.Payee &&
           exp.Amount == entry.Amount {
            // Link them
            exp.Status = "matched"
            exp.MatchedEntry = entry.Id
            entry.MatchedExpectation = exp.Id
            return exp, nil
        }
    }

    return nil, nil
}
```

---

## Project Structure

```
time-is-money/
├── main.go                 # Application entry point
├── justfile                # Build commands
├── go.mod
├── go.sum
├── docs/
│   ├── spec.md
│   └── implementation.md
├── assets/
│   ├── embed.go            # go:embed directives
│   ├── css/
│   │   └── tabler.min.css
│   ├── js/
│   │   ├── tabler.min.js
│   │   ├── alpine.min.js
│   │   └── app.js          # Application JavaScript
│   ├── fonts/
│   └── icons/
│       └── tabler-sprite.svg
├── internal/
│   ├── app/
│   │   └── app.go          # Pocketbase setup, hooks
│   ├── handlers/
│   │   ├── auth.go         # Login, register, logout
│   │   ├── pages.go        # Page handlers
│   │   ├── entries.go      # Entry CRUD (both actual entries and expectations)
│   │   ├── accounts.go     # Account CRUD
│   │   └── api.go          # JSON API endpoints
│   ├── services/
│   │   ├── balance.go      # Balance calculations
│   │   ├── forecast.go     # Forecasting logic
│   │   ├── recurrence.go   # RRULE handling
│   │   └── matching.go     # Auto-matching logic
│   ├── models/
│   │   └── types.go        # Shared types
│   └── templates/
│       ├── templates.go    # Template loading
│       ├── layout.html
│       ├── components/
│       ├── pages/
│       └── partials/
├── migrations/
│   └── *.go                # Pocketbase migrations
└── pb_data/                # SQLite database (gitignored)
```

---

## Pocketbase Hooks

### On Entry Create

```go
app.OnRecordAfterCreateRequest("entries").Add(func(e *core.RecordCreateEvent) error {
    // Try auto-matching
    if matched, err := services.TryAutoMatch(e.Record); err == nil && matched != nil {
        app.Dao().SaveRecord(matched)
        app.Dao().SaveRecord(e.Record)
    }
    return nil
})
```

### On Expectation Status Update

```go
app.OnRecordBeforeUpdateRequest("entries").Add(func(e *core.RecordUpdateEvent) error {
    // Only apply status validation to expectations
    if !e.Record.GetBool("is_expectation") {
        return nil
    }

    newStatus := e.Record.GetString("status")

    // Update to overdue handled by cron job, not here

    // Validate matched has entry reference
    if newStatus == "matched" && e.Record.GetString("matched_entry") == "" {
        return errors.New("matched status requires matched_entry")
    }

    return nil
})
```

### Overdue Status Cron

```go
// Run daily to mark overdue expectations
app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
    scheduler := cron.New()
    scheduler.AddFunc("0 0 * * *", func() {
        app.Dao().RunInTransaction(func(txDao *daos.Dao) error {
            records, _ := txDao.FindRecordsByExpr("entries",
                dbx.And(
                    dbx.HashExp{"is_expectation": true},
                    dbx.HashExp{"status": "pending"},
                    dbx.NewExp("date < {:now}", dbx.Params{"now": time.Now()}),
                ),
            )
            for _, r := range records {
                r.Set("status", "overdue")
                txDao.SaveRecord(r)
            }
            return nil
        })
    })
    scheduler.Start()
    return nil
})
```

---

## Security Considerations

### Data Isolation

All queries must filter by team:

```go
func findEntries(teamID string, filters ...dbx.Expression) ([]*models.Record, error) {
    exprs := append([]dbx.Expression{dbx.HashExp{"team": teamID}}, filters...)
    return app.Dao().FindRecordsByExpr("entries", dbx.And(exprs...))
}
```

### Input Validation

- All monetary amounts validated as non-negative where appropriate
- Dates validated to be within reasonable range
- Account/commodity references validated to belong to team
- Tag cycles prevented on save

### CSRF Protection

Pocketbase handles CSRF automatically for form submissions.

---

## Build and Distribution

### Justfile Commands

```just
# Build production binary
build:
    go build -ldflags="-s -w" -o bin/tim .

# Run development server
dev:
    go run . serve --http=127.0.0.1:8090

# Run tests
test:
    go test ./...

# Generate migration
migrate name:
    go run . migrate create {{name}}

# Apply migrations
migrate-up:
    go run . migrate up
```

### Asset Embedding

Embed in the executable everything under /assets.

```go
// assets/embed.go
package assets

import "embed"

//go:embed css/* js/* fonts/* icons/*
var Files embed.FS
```

---

## Testing Strategy

### Unit Tests

- `services/balance_test.go` - Balance calculation edge cases
- `services/forecast_test.go` - Projection accuracy
- `services/recurrence_test.go` - RRULE parsing and generation
- `services/matching_test.go` - Auto-match logic

### Integration Tests

Write at least one integration test for every API endpoint and page, to test the happy flow (no major problems and it loads).

- Full request/response cycles for each handler
- SSE subscription and event delivery
- Multi-user concurrent access

### Test Data

Write a script that initializes a new database instance with several instances of each collection. Take a scale parameter (1x, 10x, 100x, 1000x) that allows creating a small instance or load testing with a lot of data. Use static data, to ensure each deployment looks exactly the same.
Call the script in a `just` command, so that it can be easily executed by CI/CD when deploying a new test environment.
It should be possible to deploy a new environment, call this command, and have a full realistic app to log in to with a few given test accounts.

```go
func seedTestData(app *pocketbase.PocketBase) {
    // Create test team, users, accounts, entries
    // Used for development and integration tests
}
```


---

## Future Considerations

These are explicitly out of scope but inform current design:

1. **Tag-based budgets**: Tag hierarchy (DAG) already supports this
2. **Import/export**: Entry model has all fields needed
3. **Auto exchange rates**: Commodity type field allows API integration later
4. **Permissions**: team_members.role field reserved for future RBAC
