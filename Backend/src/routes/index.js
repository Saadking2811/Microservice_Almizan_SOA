const express = require('express');
const { services } = require('../config/services');
const { authenticate, requireRole } = require('../middleware/auth');
const { createServiceProxy } = require('../middleware/proxy');

const router = express.Router();

// ─── Auth Service (/auth/*) ───────────────────────────────────────────────────
router.use(
  services.auth.prefix,
  authenticate('auth'),
  createServiceProxy('auth', services.auth.url, services.auth.timeout)
);

// ─── User Service (/users/*) ──────────────────────────────────────────────────
router.use(
  services.user.prefix,
  authenticate('user'),
  createServiceProxy('user', services.user.url, services.user.timeout)
);

// ─── Notification Service (/notifications/*) ─────────────────────────────────
router.use(
  services.notification.prefix,
  authenticate('notification'),
  createServiceProxy('notification', services.notification.url, services.notification.timeout)
);

module.exports = router;
