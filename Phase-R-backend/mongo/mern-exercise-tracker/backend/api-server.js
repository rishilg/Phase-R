const express = require('express');
const mongoose = require('mongoose');
const cors = require('cors');
const session = require('express-session');
const passport = require('passport');
const path = require('path'); // ✅ for static video serving
require('dotenv').config();

const userRoutes = require('./routes/userRoutes');
const authRoutes = require('./routes/authRoutes'); // for Google OAuth
const uploadRoutes = require('./routes/uploadRoutes'); // ✅ New: Video Upload

const app = express();

// Middleware
app.use(cors({
  origin: 'http://localhost:3000', // or your frontend domain
  credentials: true
}));
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// Session (for Google OAuth login persistence)
app.use(session({
  secret: 'your-session-secret',
  resave: false,
  saveUninitialized: false
}));

// Initialize Passport
app.use(passport.initialize());
app.use(passport.session());

// ✅ Serve uploaded videos statically
app.use('/videos', express.static(path.join(__dirname, 'uploads')));

// Routes
app.use('/users', userRoutes);           // Manual login, signup, forgot/reset password
app.use('/auth', authRoutes);            // Google login via Passport
app.use('/api/upload', uploadRoutes);    // ✅ New: Video upload route

// MongoDB Connection
mongoose.connect(process.env.MONGO_URI, {
  useNewUrlParser: true,
  useUnifiedTopology: true
}).then(() => {
  console.log("✅ Connected to MongoDB");
}).catch(err => {
  console.error("❌ MongoDB connection error:", err);
});

// Start server
const PORT = process.env.PORT || 5000;
app.listen(PORT, () => {
  console.log(`🚀 Server running on http://localhost:${PORT}`);
});
