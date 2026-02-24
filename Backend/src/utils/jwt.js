const jwt = require('jsonwebtoken');

/**
 * Verify an access token against the shared JWT_SECRET.
 * The Auth Service signs tokens with this same secret.
 */
const verifyAccessToken = (token) => {
  return jwt.verify(token, process.env.JWT_SECRET);
};

module.exports = { verifyAccessToken };
