require('dotenv').config();
const express = require('express');
const { createDatabase } = require('./config/createDB');
const { pool, initDB } = require('./config/db');
const authRoutes = require('./routes/auth.routes');

const app = express();
const PORT = process.env.PORT || 3001;

app.use(express.json());

// ─── Health Check ─────────────────────────────────────────────────────────────
app.get('/health', (req, res) => {
  res.json({ status: 'ok', service: 'auth-service' });
});

app.use('/auth', authRoutes);

// ─── Start ───────────────────────────────────────────────────────────────────
const start = async () => {
  await createDatabase(); // create DB if it doesn't exist
  await initDB();         // create tables if they don't exist

  app.listen(PORT, () => {
    console.log(`Auth service running on port ${PORT}`);
  });
};

start();