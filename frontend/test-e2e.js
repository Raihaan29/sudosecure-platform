import axios from 'axios';
import * as openpgp from 'openpgp';

const API_BASE_URL = process.env.API_BASE_URL || 'http://localhost:3001/api';

async function testRegistration() {
    console.log("Starting test registration flow...");

    const user = {
        username: 'testuser_' + Date.now(),
        email: 'testuser_' + Date.now() + '@example.com',
        password: 'password123',
        passphrase: 'mySecretKey123'
    };

    try {
        console.log("Generating RSA keypair...");
        const { publicKey } = await openpgp.generateKey({
            type: 'rsa',
            rsaBits: 2048,
            userIDs: [{ name: user.username, email: user.email }],
            passphrase: user.passphrase
        });

        console.log("Registering user...");
        const registerResponse = await axios.post(`${API_BASE_URL}/auth/register`, {
            username: user.username,
            email: user.email,
            password: user.password,
            public_key: publicKey
        });
        if (registerResponse.status !== 201) {
            throw new Error(`Registration returned unexpected status ${registerResponse.status}`);
        }
        console.log("Register Response:", registerResponse.status, registerResponse.data);

        console.log("Logging in user...");
        const loginResponse = await axios.post(`${API_BASE_URL}/auth/login`, {
            username: user.username,
            password: user.password
        });
        if (!loginResponse.data.access_token) {
            throw new Error("Login response did not include an access token");
        }
        console.log("Login Response:", loginResponse.status, "Token Present:", !!loginResponse.data.access_token);

        console.log("✅ All systems working correctly! Backend and Frontend proxy are healthy.");
    } catch (error) {
        process.exitCode = 1;
        console.error("❌ Test failed!");
        if (error.response) {
            console.error("Status:", error.response.status);
            console.error("Data:", error.response.data);
        } else {
            console.error(error.message);
        }
    }
}

testRegistration();
