const morgan = require('morgan');
const { v4: uuidv4 } = require('uuid');
const logger = require('../utils/logger');


const requestId = (req, res, next) => {
  req.id = req.headers['x-request-id'] || uuidv4();
  res.setHeader('X-Request-ID', req.id);
  next();
};


const httpLogger = morgan(
  (tokens, req, res) => JSON.stringify({
    requestId: req.id,
    method: tokens.method(req, res),
    url: tokens.url(req, res),
    status: parseInt(tokens.status(req, res), 10),
    responseTime: `${tokens['response-time'](req, res)}ms`,
    contentLength: tokens.res(req, res, 'content-length') || 0,
    userAgent: tokens['user-agent'](req, res),
    ip: req.ip,
    userId: req.user?.sub || null,
    forwardedTo: req.forwardedTo || null,
  }),
  {
    stream: {
      write: (msg) => {
        const data = JSON.parse(msg.trim());
        const level = data.status >= 500 ? 'error' : data.status >= 400 ? 'warn' : 'info';
        logger[level]('HTTP', data);
      },
    },
  }
);


const errorLogger = (err, req, res, next) => {
  logger.error('Unhandled error', {
    requestId: req.id,
    message: err.message,
    stack: process.env.NODE_ENV !== 'production' ? err.stack : undefined,
    path: req.path,
    method: req.method,
  });
  next(err);
};

module.exports = { requestId, httpLogger, errorLogger };
