/**
 * Time-is-Money – real-time collaboration via Pocketbase SSE subscriptions.
 *
 * When another team member creates, updates, or deletes an entry/expectation,
 * the timeline on the current user's page updates automatically without a full
 * page reload.
 *
 * Context (teamID, authToken) is read from the #tim-context element injected
 * by the server-side layout via data attributes.
 */

(function () {
  'use strict';

  const ctx = document.getElementById('tim-context');
  const teamID = ctx ? ctx.dataset.teamId : null;
  const authToken = ctx ? ctx.dataset.authToken : null;

  // Only run on pages that have a timeline-groups container.
  const timelineContainer = document.querySelector('.timeline-groups');
  if (!timelineContainer || !teamID || !authToken) return;

  // --- Pocketbase SSE client (native EventSource, no SDK required) ---

  // Pocketbase realtime endpoint
  const sseURL = '/api/realtime';

  let clientID = null;
  let es = null;

  function connect() {
    es = new EventSource(sseURL);

    es.addEventListener('PB_CONNECT', function (e) {
      const data = JSON.parse(e.data);
      clientID = data.clientId;
      subscribeToEntries();
    });

    es.addEventListener('entries', handleEntryEvent);

    es.onerror = function () {
      // On error close and reconnect after a short delay
      es.close();
      setTimeout(connect, 5000);
    };
  }

  function subscribeToEntries() {
    if (!clientID) return;

    // Subscribe to all entries – we filter by team client-side
    fetch('/api/realtime', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': authToken,
      },
      body: JSON.stringify({
        clientId: clientID,
        subscriptions: ['entries'],
      }),
    }).catch(function () {
      // subscription failed – not critical, page still works without realtime
    });
  }

  function handleEntryEvent(e) {
    let payload;
    try {
      payload = JSON.parse(e.data);
    } catch (_) {
      return;
    }

    const record = payload.record;
    const action = payload.action;

    if (!record) return;

    // Ignore events from other teams
    if (record.team !== teamID) return;

    if (action === 'create') {
      addOrRefreshEntry(record.id);
    } else if (action === 'update') {
      addOrRefreshEntry(record.id);
    } else if (action === 'delete') {
      removeEntry(record.id);
    }
  }

  /**
   * Fetch the rendered HTML partial for an entry and either replace the
   * existing DOM node (update) or prepend it to the timeline (create).
   */
  function addOrRefreshEntry(id) {
    fetch('/partials/entry/' + id, {
      headers: { 'Authorization': authToken },
    })
      .then(function (r) {
        if (!r.ok) return null;
        return r.text();
      })
      .then(function (html) {
        if (!html) return;

        const existing = document.getElementById('entry-' + id);
        if (existing) {
          // Replace in-place
          const tmp = document.createElement('div');
          tmp.innerHTML = html;
          const newNode = tmp.firstElementChild;
          if (newNode) existing.replaceWith(newNode);
        } else {
          // New entry: prepend to the first date group's list, or create a
          // temporary group at the top. For simplicity, reload the page so
          // the date grouping stays correct.
          window.location.reload();
        }
      })
      .catch(function () {});
  }

  /**
   * Remove an entry row from the DOM when the record is deleted remotely.
   */
  function removeEntry(id) {
    const el = document.getElementById('entry-' + id);
    if (el) {
      el.remove();
    }
  }

  // Start the SSE connection
  connect();
})();

// Disable submit buttons on form submission to prevent double-submits.
document.addEventListener('submit', function (e) {
  const form = e.target;
  const btn = form.querySelector('button[type="submit"]');
  if (btn) {
    btn.disabled = true;
    btn.style.opacity = '0.65';
  }
});
