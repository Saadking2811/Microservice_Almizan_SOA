const bcrypt = require('bcryptjs');
const jwt = require('jsonwebtoken');
const UserModel = require('../models/user.model');

const generateTokens = (payload) => {
    const accessToken = jwt.sign(payload, process.env.JWT_SECRET, {
        expiresIn: process.env.JWT_EXPIRES_IN || '1h',
    });
    const refreshToken = jwt.sign(payload, process.env.JWT_REFRESH_SECRET, {
        expiresIn: process.env.JWT_REFRESH_EXPIRES_IN || '7d',
    });
    return { accessToken, refreshToken };
};

const AuthController ={
    login: async (req, res) => {
        try{
            const {email, password} = req.body;

            if(!email || !password){
                return res.status(400).json({message: 'Email and password are required'});
            }

            const user = await UserModel.findByEmail(email);
            if(!user){
                return res.status(401).json({message: 'Invalid credentials'});
            }

            const isMatch = await bcrypt.compare(password, user.password);
            if(!isMatch){
                return res.status(401).json({message: 'Invalid credentials'});
            }

            const payload = { sub: user.id, email: user.email, role: user.role };
            const { accessToken, refreshToken } = generateTokens(payload);

            res.json({ 
                accessToken, 
                refreshToken,
                user: {
                    id: user.id,
                    name: user.name,
                    email: user.email,
                    role: user.role,
                    created_at: user.created_at
                }
            });
        }
        catch(err){
            console.error('Login error:', err.message);
            res.status(500).json({message: 'Server error'});
        }
    },
    register: async (req, res) => {
        try{
            const {name, email, password} = req.body;
            if(!name || !email || !password){
                return res.status(400).json({message: 'Name, email and password are required'});
            }

            const hashed = await bcrypt.hash(password, 10);
            const newUser = await UserModel.create({name, email, password: hashed});

            const payload = { sub: newUser.id, email: newUser.email, role: newUser.role };
            const { accessToken, refreshToken } = generateTokens(payload);

            res.status(201).json({ 
                accessToken, 
                refreshToken,
                user: {
                    id: newUser.id,
                    name: newUser.name,
                    email: newUser.email,
                    role: newUser.role,
                    created_at: newUser.created_at
                }
            });


        }
        catch(err){
            console.error('Register error:', err.message);
            res.status(500).json({message: 'Server error'});
        }
    },
};
module.exports = AuthController;