const router = require('express').Router();
const passport = require('passport');

// Start OAuth flow using .route().get()
router.route('/google').get(
  passport.authenticate('google', {
    scope: ['profile', 'email'],
  })
);

// OAuth callback route
router.route('/google/callback').get(
  passport.authenticate('google', {
    failureRedirect: 'http://localhost:3000/login',
    successRedirect: 'http://localhost:3000/profile',
  })
);

module.exports = router;
