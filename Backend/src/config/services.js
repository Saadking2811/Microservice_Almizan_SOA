/**
 * services.js — Central service registry for Al Mizan
 *
 * Each entry defines:
 *   - url:       Base URL of the microservice (from env)
 *   - prefix:    The gateway path prefix that routes to this service
 *   - public:    Routes (relative to prefix) that bypass JWT auth
 *   - timeout:   Max ms to wait for the service to respond
 */

const services = {
  auth: {
    url: process.env.AUTH_SERVICE_URL || 'http://localhost:3001',
    prefix: '/auth',
    timeout: 5000,
    // All auth routes are public — the service handles its own credential checks
    public: ['/login', '/register', '/refresh', '/forgot-password', '/reset-password'],
  },

  user: {
    url: process.env.USER_SERVICE_URL || 'http://localhost:3002',
    prefix: '/users',
    timeout: 8000,
    // No public routes — all user routes require a valid JWT
    public: [],
  },

  notification: {
    url: process.env.NOTIFICATION_SERVICE_URL || 'http://localhost:3003',
    prefix: '/notifications',
    timeout: 8000,
    public: [],
  },
};

/**
 * isPublicRoute — checks whether a given path is exempt from auth.
 * @param {string} serviceKey  - key in the services map (e.g. 'auth')
 * @param {string} path        - full request path (e.g. '/auth/login')
 */
const isPublicRoute = (serviceKey, path) => {
  const service = services[serviceKey];
  if (!service) return false;
  const relativePath = path.replace(service.prefix, '') || '/';
  return service.public.some((pub) => relativePath === pub || relativePath.startsWith(pub + '/'));
};

module.exports = { services, isPublicRoute };
