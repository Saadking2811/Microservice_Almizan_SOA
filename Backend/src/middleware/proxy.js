const { createProxyMiddleware } = require('http-proxy-middleware');
const logger = require('../utils/logger');

/**
 * createServiceProxy — factory that returns a configured reverse proxy
 * for a given downstream microservice.
 *
 * @param {string} serviceKey  - name of the service (for logging)
 * @param {string} targetUrl   - base URL of the service
 * @param {number} timeout     - request timeout in ms
 */
const createServiceProxy = (serviceKey, targetUrl, timeout = 8000) => {
  return createProxyMiddleware({
    target: targetUrl,
    changeOrigin: true,
    timeout,
    proxyTimeout: timeout,

    on: {
      proxyReq: (proxyReq, req) => {
        // Forward the correlation ID so the service logs the same requestId
        proxyReq.setHeader('X-Request-ID', req.id);

        // Tag the request with the gateway origin (useful for service-to-service trust)
        proxyReq.setHeader('X-Forwarded-By', 'al-mizan-gateway');

        // Track where this request is going (used in access logs)
        req.forwardedTo = targetUrl;

        logger.info(`Proxying to ${serviceKey}`, {
          requestId: req.id,
          method: req.method,
          path: req.path,
          target: targetUrl,
        });
      },

      proxyRes: (proxyRes, req) => {
        const level = proxyRes.statusCode >= 500 ? 'error'
                    : proxyRes.statusCode >= 400 ? 'warn'
                    : 'info';

        logger[level](`Response from ${serviceKey}`, {
          requestId: req.id,
          status: proxyRes.statusCode,
          service: serviceKey,
        });
      },

      error: (err, req, res) => {
        logger.error(`Proxy error for ${serviceKey}`, {
          requestId: req.id,
          message: err.message,
          code: err.code,
          target: targetUrl,
        });

        // Distinguish between a service being down vs other errors
        const isUnavailable = ['ECONNREFUSED', 'ECONNRESET', 'ETIMEDOUT', 'ENOTFOUND'].includes(err.code);

        res.status(isUnavailable ? 503 : 502).json({
          error: isUnavailable ? 'Service Unavailable' : 'Bad Gateway',
          message: isUnavailable
            ? `The ${serviceKey} service is currently unavailable. Please try again later.`
            : `An error occurred while communicating with the ${serviceKey} service.`,
          requestId: req.id,
        });
      },
    },
  });
};

module.exports = { createServiceProxy };
