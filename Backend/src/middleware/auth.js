const { verifyAccessToken } = require('../utils/jwt');
const { isPublicRoute } = require('../config/services');
const logger = require('../utils/logger');

const authenticate = (serviceKey) => (req, res, next) => {
  // Skip auth for public routes (e.g. /auth/login)
  if (isPublicRoute(serviceKey, req.path)) {
    return next();
  }

  const authHeader = req.headers['authorization'];
  if (!authHeader?.startsWith('Bearer ')) {
    logger.warn('Auth: missing token', { requestId: req.id, path: req.path });
    return res.status(401).json({ error: 'Unauthorized', message: 'Missing or invalid Authorization header.' });
  }

  const token = authHeader.split(' ')[1];

  try {
    const decoded = verifyAccessToken(token);
    req.user = decoded;

    // Propagate identity to downstream services as trusted headers
    req.headers['x-user-id']    = String(decoded.sub || decoded.id || '');
    req.headers['x-user-role']  = String(decoded.role || '');
    req.headers['x-user-email'] = String(decoded.email || '');

    logger.info('Auth: verified', {
      requestId: req.id,
      userId: decoded.sub || decoded.id,
      role: decoded.role,
      service: serviceKey,
    });

    next();
  } catch (err) {
    const isExpired = err.name === 'TokenExpiredError';
    logger.warn(`Auth: ${err.message}`, { requestId: req.id, path: req.path });
    return res.status(401).json({
      error: 'Unauthorized',
      message: isExpired ? 'Token has expired.' : 'Invalid token.',
    });
  }
};

const requireRole = (...roles) => (req, res, next) => {
  if (!req.user) {
    return res.status(401).json({ error: 'Unauthorized', message: 'Not authenticated.' });
  }
  if (!roles.includes(req.user.role)) {
    logger.warn('Auth: insufficient role', {
      requestId: req.id,
      userId: req.user.sub,
      required: roles,
      actual: req.user.role,
    });
    return res.status(403).json({ error: 'Forbidden', message: 'Insufficient permissions.' });
  }
  next();
};

module.exports = { authenticate, requireRole };
