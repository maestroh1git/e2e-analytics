/**
 * E2E Analytics - Self-hosted analytics for web
 *
 * Usage:
 * <script src="https://your-cdn.com/analytics.js"></script>
 * <script>
 *   E2EAnalytics.init({
 *     endpoint: 'https://analytics.yourapp.com',
 *     projectId: 'your-project-id'
 *   });
 *
 *   E2EAnalytics.track('page_view');
 *   E2EAnalytics.identify('user-123', { plan: 'premium' });
 * </script>
 */

(function(window) {
  'use strict';

  const STORAGE_PREFIX = 'e2e_';
  const DEFAULT_FLUSH_AT = 20;
  const DEFAULT_FLUSH_INTERVAL = 30000; // 30 seconds
  const DEFAULT_SESSION_TIMEOUT = 30 * 60 * 1000; // 30 minutes

  class E2EAnalytics {
    constructor() {
      this.config = null;
      this.anonymousId = null;
      this.userId = null;
      this.sessionId = null;
      this.eventQueue = [];
      this.flushTimer = null;
      this.lastActivity = Date.now();
      this.initialized = false;
    }

    /**
     * Initialize the analytics SDK
     */
    init(options) {
      if (this.initialized) {
        console.warn('[E2EAnalytics] Already initialized');
        return;
      }

      this.config = {
        endpoint: options.endpoint.replace(/\/$/, ''),
        projectId: options.projectId,
        debug: options.debug || false,
        flushAt: options.flushAt || DEFAULT_FLUSH_AT,
        flushInterval: options.flushInterval || DEFAULT_FLUSH_INTERVAL,
        sessionTimeout: options.sessionTimeout || DEFAULT_SESSION_TIMEOUT,
        trackPageViews: options.trackPageViews !== false,
        trackClicks: options.trackClicks || false,
      };

      // Get or create anonymous ID
      this.anonymousId = this._getStorage('anonymous_id');
      if (!this.anonymousId) {
        this.anonymousId = this._generateId();
        this._setStorage('anonymous_id', this.anonymousId);
      }

      // Get stored user ID
      this.userId = this._getStorage('user_id');

      // Start session
      this._startSession();

      // Setup flush timer
      this.flushTimer = setInterval(() => this.flush(), this.config.flushInterval);

      // Track page views
      if (this.config.trackPageViews) {
        this._trackPageView();
        this._setupHistoryListener();
      }

      // Track clicks
      if (this.config.trackClicks) {
        this._setupClickTracking();
      }

      // Handle page unload
      window.addEventListener('beforeunload', () => {
        this.flush();
        this._endSession();
      });

      // Handle visibility change
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'hidden') {
          this.flush();
        } else {
          this._checkSession();
        }
      });

      this.initialized = true;
      this._log('Initialized');
    }

    /**
     * Track an event
     */
    track(eventName, properties = {}) {
      if (!this.initialized) {
        console.warn('[E2EAnalytics] Not initialized. Call init() first.');
        return;
      }

      this._checkSession();

      const event = {
        project_id: this.config.projectId,
        session_id: this.sessionId,
        anonymous_id: this.anonymousId,
        user_id: this.userId,
        event_name: eventName,
        properties: properties,
        context: this._getContext(),
        timestamp: new Date().toISOString(),
      };

      this.eventQueue.push(event);
      this._log(`Event queued: ${eventName}`);

      if (this.eventQueue.length >= this.config.flushAt) {
        this.flush();
      }
    }

    /**
     * Identify a user
     */
    identify(userId, traits = {}) {
      if (!this.initialized) {
        console.warn('[E2EAnalytics] Not initialized. Call init() first.');
        return;
      }

      this.userId = userId;
      this._setStorage('user_id', userId);

      this._sendRequest('/v1/identify', {
        project_id: this.config.projectId,
        user_id: userId,
        anonymous_id: this.anonymousId,
        traits: traits,
      });

      this._log(`User identified: ${userId}`);
    }

    /**
     * Track a page view
     */
    page(name, properties = {}) {
      this.track('page_view', {
        page_name: name || document.title,
        page_url: window.location.href,
        page_path: window.location.pathname,
        page_referrer: document.referrer,
        ...properties,
      });
    }

    /**
     * Reset user (call on logout)
     */
    reset() {
      this.flush();
      this.userId = null;
      this._removeStorage('user_id');
      this.anonymousId = this._generateId();
      this._setStorage('anonymous_id', this.anonymousId);
      this._startSession();
      this._log('Reset');
    }

    /**
     * Flush queued events
     */
    flush() {
      if (this.eventQueue.length === 0) return;

      const events = [...this.eventQueue];
      this.eventQueue = [];

      this._sendRequest('/v1/track/batch', {
        project_id: this.config.projectId,
        events: events,
      }).catch(() => {
        // Re-add events on failure
        this.eventQueue.unshift(...events);
      });

      this._log(`Flushed ${events.length} events`);
    }

    // Private methods

    _startSession() {
      this.sessionId = this._generateId();
      this.lastActivity = Date.now();

      this._sendRequest('/v1/session/start', {
        project_id: this.config.projectId,
        session_id: this.sessionId,
        anonymous_id: this.anonymousId,
        user_id: this.userId,
        context: this._getContext(),
      });

      this._log(`Session started: ${this.sessionId}`);
    }

    _endSession() {
      this._sendRequest('/v1/session/end', {
        project_id: this.config.projectId,
        session_id: this.sessionId,
      });
    }

    _checkSession() {
      const now = Date.now();
      if (now - this.lastActivity > this.config.sessionTimeout) {
        this._startSession();
      }
      this.lastActivity = now;
    }

    _getContext() {
      const urlParams = new URLSearchParams(window.location.search);

      return {
        platform: 'web',
        browser: this._getBrowser(),
        page_url: window.location.href,
        page_path: window.location.pathname,
        page_title: document.title,
        referrer: document.referrer,
        utm_source: urlParams.get('utm_source') || undefined,
        utm_medium: urlParams.get('utm_medium') || undefined,
        utm_campaign: urlParams.get('utm_campaign') || undefined,
        utm_content: urlParams.get('utm_content') || undefined,
        utm_term: urlParams.get('utm_term') || undefined,
        locale: navigator.language,
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      };
    }

    _getBrowser() {
      const ua = navigator.userAgent;
      if (ua.includes('Firefox')) return 'Firefox';
      if (ua.includes('Chrome')) return 'Chrome';
      if (ua.includes('Safari')) return 'Safari';
      if (ua.includes('Edge')) return 'Edge';
      if (ua.includes('Opera')) return 'Opera';
      return 'Unknown';
    }

    _trackPageView() {
      this.page();
    }

    _setupHistoryListener() {
      const originalPushState = history.pushState;
      const originalReplaceState = history.replaceState;

      history.pushState = (...args) => {
        originalPushState.apply(history, args);
        this._trackPageView();
      };

      history.replaceState = (...args) => {
        originalReplaceState.apply(history, args);
        this._trackPageView();
      };

      window.addEventListener('popstate', () => this._trackPageView());
    }

    _setupClickTracking() {
      document.addEventListener('click', (e) => {
        const target = e.target.closest('a, button, [data-track]');
        if (!target) return;

        const trackData = target.dataset.track;
        if (trackData) {
          try {
            const data = JSON.parse(trackData);
            this.track(data.event || 'click', data.properties || {});
          } catch {
            this.track('click', { element: trackData });
          }
        } else if (target.tagName === 'A') {
          this.track('link_click', {
            href: target.href,
            text: target.innerText?.substring(0, 100),
          });
        } else if (target.tagName === 'BUTTON') {
          this.track('button_click', {
            text: target.innerText?.substring(0, 100),
            id: target.id || undefined,
          });
        }
      });
    }

    _generateId() {
      return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
        const r = (Math.random() * 16) | 0;
        const v = c === 'x' ? r : (r & 0x3) | 0x8;
        return v.toString(16);
      });
    }

    _getStorage(key) {
      try {
        return localStorage.getItem(STORAGE_PREFIX + key);
      } catch {
        return null;
      }
    }

    _setStorage(key, value) {
      try {
        localStorage.setItem(STORAGE_PREFIX + key, value);
      } catch {
        // Storage not available
      }
    }

    _removeStorage(key) {
      try {
        localStorage.removeItem(STORAGE_PREFIX + key);
      } catch {
        // Storage not available
      }
    }

    async _sendRequest(path, data) {
      try {
        const response = await fetch(this.config.endpoint + path, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data),
          keepalive: true,
        });

        if (!response.ok) {
          throw new Error(`HTTP ${response.status}`);
        }

        return response.json();
      } catch (error) {
        this._log(`Request failed: ${error.message}`);
        throw error;
      }
    }

    _log(message) {
      if (this.config?.debug) {
        console.log(`[E2EAnalytics] ${message}`);
      }
    }
  }

  // Export as singleton
  window.E2EAnalytics = new E2EAnalytics();

})(window);
