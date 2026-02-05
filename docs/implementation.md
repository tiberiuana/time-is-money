# Time-is-Money Implementation Details

## Technology Stack

- **Backend**: Go with Pocketbase as the framework
- **Database**: SQLite via Pocketbase migrations
- **Frontend**: Server-side rendered HTML with minimal JavaScript
- **Interactivity**: Alpine.js for UI behavior
- **Styling**: Tabler UI framework with Tabler Icons
- **Real-time**: Pocketbase SSE subscriptions
- **Build**: `just` command runner via `justfile`
- **Distribution**: Single executable with embedded assets

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      Single Executable                       │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Tabler    │  │  Alpine.js  │  │   Tabler Icons      │  │
│  │   CSS/JS    │  │             │  │   (SVG sprites)     │  │
│  └─────────────┴──┴─────────────┴──┴─────────────────────┘  │
│                     Embedded Assets                          │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐│
│  │              Go HTTP Handlers (html/template)           ││
│  │  • Page handlers (dashboard, timeline, accounts, etc.)  ││
│  │  • HTMX partial handlers for dynamic updates            ││
│  │  • Form submission handlers                             ││
│  └─────────────────────────────────────────────────────────┘│
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐│
│  │                 Pocketbase Core                         ││
│  │  • Collections (data model)                             ││
│  │  • Authentication (email/password)                      ││
│  │  • Real-time SSE subscriptions                          ││
│  │  • Record hooks (validation, side effects)              ││
│  │  • Admin UI (separate route)                            ││
│  └─────────────────────────────────────────────────────────┘│
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐│
│  │                    SQLite Database                      ││
│  └─────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────┘
```

### Request Flow

1. User requests a page (e.g., `/dashboard`)
2. Go handler authenticates via Pocketbase session
3. Handler queries Pocketbase collections
4. Handler renders HTML template with data
5. Browser receives full HTML page
6. Alpine.js initializes interactive components
7. SSE connection established for real-time updates

---

## Data Model (Pocketbase Collections)

### Monetary Value Storage

All monetary amounts are stored as `uint64` representing the smallest useful unit:
- EUR/USD: cents (2 decimal places) → $10.99 stored as `1099`
- BTC: satoshis (8 decimal places) → 0.00000001 BTC stored as `1`
- Custom commodities: default to 2 decimal places

Each commodity record stores its `decimals` field to enable proper display conversion.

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
| base_currency | relation | → commodities, required |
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

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| code | text | Required (e.g., "EUR", "AAPL", "BTC") |
| name | text | Display name (e.g., "Euro", "Apple Inc.") |
| symbol | text | Optional (e.g., "€", "$") |
| decimals | number | Default 2, range 0-8 |
| type | select | "currency", "stock", "crypto", "other" |
| created | datetime | Auto |

**Unique constraint**: (team, code)

#### `accounts`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| name | text | Required |
| type | select | "checking", "savings", "credit_card", "loan", "mortgage", "investment", "wallet", "custom" |
| institution | text | Optional |
| primary_currency | relation | → commodities, required |
| allowed_currencies | relation[] | → commodities, null = any allowed |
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

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| kind | select | "transaction", "balance_assertion", "exchange_rate", "event" |
| date | datetime | Required, stored in team timezone |
| account | relation | → accounts, required for transaction/balance_assertion |
| amount | number | uint64, required for transaction/balance_assertion/exchange_rate |
| commodity | relation | → commodities, required for transaction/balance_assertion |
| from_commodity | relation | → commodities, for exchange_rate |
| to_commodity | relation | → commodities, for exchange_rate |
| rate | number | uint64, for exchange_rate (to_commodity per 1 from_commodity) |
| payee | text | Optional, for transactions |
| description | text | Optional |
| tags | relation[] | → tags |
| linked_entry | relation | → entries, for transfer pairs |
| matched_expectation | relation | → expectations |
| created_by | relation | → users |
| created | datetime | Auto |
| updated | datetime | Auto |

**Indexes**:
- (team, date) for timeline queries
- (team, account, date) for account views
- (team, account, commodity, date) for balance calculations

#### `expectations`

| Field | Type | Notes |
|-------|------|-------|
| id | string | PK |
| team | relation | → teams, required |
| kind | select | "transaction", "balance_assertion", "exchange_rate", "event" |
| date | datetime | Required, stored in team timezone |
| account | relation | → accounts |
| amount | number | uint64 |
| commodity | relation | → commodities |
| from_commodity | relation | → commodities |
| to_commodity | relation | → commodities |
| rate | number | uint64 |
| payee | text | Optional |
| description | text | Optional |
| tags | relation[] | → tags |
| status | select | "pending", "overdue", "matched", "ignored" |
| matched_entry | relation | → entries |
| series_id | text | Groups recurring expectations |
| recurrence_rule | text | RRULE string (RFC 5545) |
| recurrence_end | datetime | When to stop generating |
| created_by | relation | → users |
| created | datetime | Auto |
| updated | datetime | Auto |

**Indexes**:
- (team, date) for timeline queries
- (team, status) for overdue filtering
- (series_id) for recurring series operations

---

## Authentication

### Email/Password Authentication

Use Pocketbase's built-in auth with these settings:

```go
// In main.go or app setup
app.Settings().Meta.AppName = "Time-is-Money"
app.Settings().Meta.AppUrl = "https://your-domain.com"

// Email verification required
usersCollection.Options.RequireEmail = true
usersCollection.Options.MinPasswordLength = 8
```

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

### Storage Format

```go
type MonetaryAmount struct {
    Value    uint64 // Smallest unit
    Decimals uint8  // From commodity
}

// Convert from user input
func ParseAmount(s string, decimals uint8) (uint64, error) {
    // "10.99" with decimals=2 → 1099
    multiplier := math.Pow10(int(decimals))
    f, err := strconv.ParseFloat(s, 64)
    if err != nil {
        return 0, err
    }
    return uint64(math.Round(f * multiplier)), nil
}

// Convert for display
func FormatAmount(value uint64, decimals uint8) string {
    // 1099 with decimals=2 → "10.99"
    divisor := math.Pow10(int(decimals))
    return strconv.FormatFloat(float64(value)/divisor, 'f', int(decimals), 64)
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

    // Create individual expectations
    for _, date := range occurrences {
        exp := template.Clone()
        exp.ID = uuid.New().String()
        exp.Date = date
        exp.SeriesID = seriesID
        exp.RecurrenceRule = rrule
        exp.RecurrenceEnd = endDate
        exp.Status = "pending"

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
    records, err := app.Dao().FindRecordsByExpr("expectations",
        dbx.And(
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

            pb.collection('expectations').subscribe('*', (e) => {
                // Similar handling
            });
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

### Page Templates

```
internal/templates/
├── layout.html          # Base layout with sidebar
├── components/
│   ├── sidebar.html     # Account list, grouped by institution
│   ├── timeline.html    # Timeline component
│   ├── entry-row.html   # Single entry display
│   ├── entry-form.html  # Entry create/edit form
│   ├── modal.html       # Modal wrapper
│   └── ...
├── pages/
│   ├── login.html
│   ├── register.html
│   ├── dashboard.html
│   ├── timeline.html
│   ├── account.html
│   ├── settings.html
│   └── ...
└── partials/            # HTMX partial responses
    ├── entry.html
    ├── expectation.html
    └── ...
```

### Layout Structure

```html
<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/assets/css/tabler.min.css">
    <script defer src="/assets/js/alpine.min.js"></script>
</head>
<body class="d-flex flex-column">
    <div class="page">
        <!-- Sidebar -->
        <aside class="navbar navbar-vertical">
            {{ template "sidebar" . }}
        </aside>

        <!-- Main content -->
        <div class="page-wrapper">
            <div class="page-header">
                {{ template "header" . }}
            </div>
            <div class="page-body">
                {{ block "content" . }}{{ end }}
            </div>
        </div>
    </div>

    <!-- Modal container -->
    <div id="modal-container"></div>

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
        <button @click="filter = 'expectations'" :class="{ 'active': filter === 'expectations' }">Expected</button>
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
| GET | `/partials/entry/:id` | partialEntry | Entry HTML fragment |
| GET | `/partials/expectation/:id` | partialExpectation | Expectation fragment |
| GET | `/partials/timeline` | partialTimeline | Timeline fragment (with filters) |
| POST | `/entries` | createEntry | Create new entry |
| PUT | `/entries/:id` | updateEntry | Update entry |
| DELETE | `/entries/:id` | deleteEntry | Delete entry |
| POST | `/expectations` | createExpectation | Create expectation |
| PUT | `/expectations/:id` | updateExpectation | Update expectation |
| POST | `/expectations/:id/confirm` | confirmExpectation | Convert to entry |
| POST | `/expectations/:id/match` | matchExpectation | Match to existing entry |
| POST | `/expectations/:id/ignore` | ignoreExpectation | Dismiss expectation |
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
    IsActual bool // true for entries, false for expectations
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

    // Get pending expectations
    expectations := findExpectations(account, commodity, time.Now(), endDate, "pending")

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
func TryAutoMatch(entry *Entry) (*Expectation, error) {
    // Find expectations within matching window
    windowStart := entry.Date.Add(-24 * time.Hour * 30) // -1 month
    windowEnd := entry.Date.Add(24 * time.Hour * 30)    // +1 month

    candidates := findExpectations(
        entry.Account,
        entry.Commodity,
        windowStart,
        windowEnd,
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
│   │   ├── entries.go      # Entry CRUD
│   │   ├── expectations.go # Expectation CRUD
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
app.OnRecordBeforeUpdateRequest("expectations").Add(func(e *core.RecordUpdateEvent) error {
    oldStatus := e.Record.Original().GetString("status")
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
            records, _ := txDao.FindRecordsByExpr("expectations",
                dbx.And(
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

- Full request/response cycles for each handler
- SSE subscription and event delivery
- Multi-user concurrent access

### Test Data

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
