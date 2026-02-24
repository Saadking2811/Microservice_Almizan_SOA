require('dotenv').config();
const express = require('express');
const helmet = require('helmet');
const cors = require('cors');
const rateLimit = require('express-rate-limit');

const { requestId, httpLogger, errorLogger } = require('./middleware/logging');
const logger = require('./utils/logger');
const routes = require('./routes');

const app = express();
const PORT = process.env.PORT || 3000;

app.use(helmet());
app.use(cors({
  origin: process.env.CORS_ORIGIN || '*',
  methods: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS'],
  allowedHeaders: ['Content-Type', 'Authorization', 'X-Request-ID'],
}));

app.use(rateLimit({
  windowMs: 15 * 60 * 1000, // 15 minutes
  max: 200,
  standardHeaders: true,
  legacyHeaders: false,
  message: { error: 'Too Many Requests', message: 'Rate limit exceeded. Please try again later.' },
}));


app.use('/health', express.json());

app.use(requestId);
app.use(httpLogger);

app.get('/health', (req, res) => {
  res.json({
    status: 'ok',
    service: 'al-mizan-gateway',
    timestamp: new Date().toISOString(),
    uptime: process.uptime(),
  });
});

app.use('/', routes);

app.use((req, res) => {
  res.status(404).json({
    error: 'Not Found',
    message: `No service is registered for ${req.method} ${req.path}`,
    requestId: req.id,
  });
});

app.use(errorLogger);

app.use((err, req, res, next) => {
  const status = err.status || err.statusCode || 500;
  res.status(status).json({
    error: status === 500 ? 'Internal Server Error' : err.name || 'Error',
    message: status === 500 && process.env.NODE_ENV === 'production'
      ? 'An unexpected error occurred.'
      : err.message,
    requestId: req.id,
  });
});


app.listen(PORT, () => {
  logger.info('Al Mizan Gateway started', {
    port: PORT,
    env: process.env.NODE_ENV || 'development',
    services: {
      auth: process.env.AUTH_SERVICE_URL || 'http://localhost:3001',
      user: process.env.USER_SERVICE_URL || 'http://localhost:3002',
      notification: process.env.NOTIFICATION_SERVICE_URL || 'http://localhost:3003',
    },
  });
});

module.exports = app;
