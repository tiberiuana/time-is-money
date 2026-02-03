# Time-is-Money Specification

TiM keeps track of money events, in and out, on a timeline.
Events are mostly transfers, but can also be things like commodity price updates.
Events can be actual (facts) or expected. Expected events need to be manually converted to actual events.
Transfers have a partner, date (and time, defaults to end of the day), description, tags, value, currency.
Events can have repeat rules (like a calendar event).

The goals are 
- to track what happened (money in, out, tagged as needed)
- to know what to expect at some future date, based on expected in/out transfers (e.g. will there be enough money in the account if monthly and yearly invoices are paid automaticaly on date A, and the salary payment happens on date B).

## Functional

## Interface

Views:
- dashboard view: a few general metrics, like the current sum of all accounts 
- transactions view: a table of transactions
    - the account view can display a single account, or a subset of accounts, based on a filter, defaulting to all accounts
- sidebar with list of accounts

Real time editing: several (typically two) users are able to edit the same view, insert/modify events, at the same time. Edits one makes should be visible to the other as soon as possible, in real time. In case conflicts still happen (edits before updates were propagated), it's OK for the last write to win and overwrite previous data (no conflict resolution or locking).


