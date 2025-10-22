const router = require('express').Router();
const User = require('../models/User');

// ✅ Login
router.route('/login').post(async (req, res) => {
  const { email, password } = req.body;

  try {
    const user = await User.findOne({ email });

    if (!user)
      return res.status(400).json({ message: "User does not exist" });

    if (!user.password)
      return res.status(400).json({ message: "User signed up with Google. Use Google login." });

    if (user.password !== password)
      return res.status(401).json({ message: "Invalid password" });

    return res.status(200).json({ message: "Login successful", user });

  } catch (err) {
    console.error("Login error:", err);
    return res.status(500).json({ message: "Internal server error" });
  }
});

// ✅ Get all users
router.route('/').get((req, res) => {
  User.find()
    .then(users => res.json(users))
    .catch(err => res.status(400).json({ message: 'Error: ' + err }));
});

// ✅ Signup
router.route('/add').post(async (req, res) => {
  const { email, password, name, firstName, lastName, age } = req.body;

  if (!email || !password)
    return res.status(400).json({ message: "Email and password are required" });

  try {
    const existingUser = await User.findOne({ email });
    if (existingUser)
      return res.status(400).json({ message: "User already exists" });

    const newUser = new User({
      email,
      password,
      name,
      firstName,
      lastName,
      age
    });

    await newUser.save();
    res.status(201).json({ message: "User added successfully" });

  } catch (err) {
    console.error("Signup error:", err);
    res.status(500).json({ message: "Error: " + err.message });
  }
});

// ✅ Forgot Password (OTP simulation)
router.route('/forgot-password').post(async (req, res) => {
  const { email } = req.body;

  try {
    const user = await User.findOne({ email });
    if (!user)
      return res.status(404).json({ message: "Email not found" });

    const otp = Math.floor(100000 + Math.random() * 900000).toString();
    user.resetOtp = otp;
    user.resetOtpExpires = Date.now() + 10 * 60 * 1000; // 10 min
    await user.save();

    console.log(`Simulated OTP for ${email}: ${otp}`);
    res.status(200).json({ message: "OTP sent to your email (simulation)" });

  } catch (err) {
    console.error("Forgot password error:", err);
    res.status(500).json({ message: "Server error" });
  }
});

// ✅ Reset Password using OTP
router.route('/reset-password').post(async (req, res) => {
  const { email, otp, password } = req.body;

  try {
    const user = await User.findOne({ email });

    if (!user || user.resetOtp !== otp || Date.now() > user.resetOtpExpires)
      return res.status(400).json({ message: "Invalid or expired OTP" });

    if (user.password === password)
      return res.status(400).json({ message: "New password must be different from the old one" });

    user.password = password;
    user.resetOtp = undefined;
    user.resetOtpExpires = undefined;
    await user.save();

    res.status(200).json({ message: "Password reset successful" });

  } catch (err) {
    console.error("Reset password error:", err);
    res.status(500).json({ message: "Failed to reset password" });
  }
});

module.exports = router;
