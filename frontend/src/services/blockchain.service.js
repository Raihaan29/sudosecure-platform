import { ethers } from 'ethers';

const SEPOLIA_CHAIN_ID = 11155111;
const SEPOLIA_NETWORK = 'sepolia';
const ANCHOR_ADDRESS = '0x000000000000000000000000000000000000dEaD'; // Standard burn address for anchoring

class BlockchainService {
    constructor() {
        this.provider = null;
        this.signer = null;
    }

    /**
     * Check if MetaMask or compatible wallet is available
     */
    isWalletAvailable() {
        return typeof window !== 'undefined' && typeof window.ethereum !== 'undefined';
    }

    /**
     * Connect to browser wallet (MetaMask)
     */
    async connectWallet() {
        if (!this.isWalletAvailable()) {
            throw new Error('No Ethereum wallet detected. Please install MetaMask.');
        }

        try {
            // Request account access
            await window.ethereum.request({ method: 'eth_requestAccounts' });
            
            // Create provider and signer
            this.provider = new ethers.BrowserProvider(window.ethereum);
            this.signer = await this.provider.getSigner();

            return await this.signer.getAddress();
        } catch (error) {
            console.error('Failed to connect wallet:', error);
            throw new Error('Failed to connect to wallet: ' + error.message);
        }
    }

    /**
     * Ensure the wallet is connected to Sepolia testnet
     */
    async ensureSepoliaNetwork() {
        if (!this.provider) {
            await this.connectWallet();
        }

        const network = await this.provider.getNetwork();
        
        if (Number(network.chainId) !== SEPOLIA_CHAIN_ID) {
            try {
                // Request network switch
                await window.ethereum.request({
                    method: 'wallet_switchEthereumChain',
                    params: [{ chainId: `0x${SEPOLIA_CHAIN_ID.toString(16)}` }],
                });
                
                // Wait for network switch to complete
                await new Promise(resolve => setTimeout(resolve, 1000));
                
                // Refresh provider and signer after network switch
                this.provider = new ethers.BrowserProvider(window.ethereum);
                this.signer = await this.provider.getSigner();
                
                // Verify we're on Sepolia now
                const newNetwork = await this.provider.getNetwork();
                if (Number(newNetwork.chainId) !== SEPOLIA_CHAIN_ID) {
                    throw new Error('Failed to switch to Sepolia network');
                }
            } catch (switchError) {
                // If network doesn't exist, add it
                if (switchError.code === 4902) {
                    await window.ethereum.request({
                        method: 'wallet_addEthereumChain',
                        params: [
                            {
                                chainId: `0x${SEPOLIA_CHAIN_ID.toString(16)}`,
                                chainName: 'Sepolia Test Network',
                                nativeCurrency: {
                                    name: 'SepoliaETH',
                                    symbol: 'ETH',
                                    decimals: 18,
                                },
                                rpcUrls: ['https://rpc.sepolia.org'],
                                blockExplorerUrls: ['https://sepolia.etherscan.io'],
                            },
                        ],
                    });
                    
                    // Wait after adding network
                    await new Promise(resolve => setTimeout(resolve, 1000));
                    
                    // Refresh provider and signer
                    this.provider = new ethers.BrowserProvider(window.ethereum);
                    this.signer = await this.provider.getSigner();
                } else {
                    throw switchError;
                }
            }
        }
    }

    /**
     * Send blockchain anchor transaction
     * Sends anchor hash as transaction data to zero address for anchoring
     * @param {string} anchorHash - Hex-encoded SHA-256 of anchor input
     * @returns {string} Transaction hash
     */
    async sendAnchorTransaction(anchorHash) {
        try {
            // Ensure wallet is connected to Sepolia
            await this.ensureSepoliaNetwork();
            
            // Ensure anchor hash has 0x prefix
            const dataHex = anchorHash.startsWith('0x') ? anchorHash : '0x' + anchorHash;

            // Prepare transaction - send to zero address with anchor hash as data
            const tx = {
                to: ANCHOR_ADDRESS,
                value: 0,
                data: dataHex,
            };

            console.log('Sending blockchain anchor transaction:', tx);

            // Send transaction
            const transaction = await this.signer.sendTransaction(tx);

            console.log('Transaction sent:', transaction.hash);

            // Return transaction hash immediately (don't wait for confirmation)
            return transaction.hash;
        } catch (error) {
            console.error('Blockchain transaction failed:', error);
            throw new Error('Failed to send blockchain transaction: ' + error.message);
        }
    }

    /**
     * Get transaction data from blockchain
     * @param {string} txHash - Transaction hash
     * @returns {object} Transaction data including data field
     */
    async getTransactionData(txHash) {
        try {
            if (!this.provider) {
                await this.connectWallet();
                await this.ensureSepoliaNetwork();
            }

            const tx = await this.provider.getTransaction(txHash);
            
            if (!tx) {
                throw new Error('Transaction not found');
            }

            return {
                hash: tx.hash,
                from: tx.from,
                to: tx.to,
                data: tx.data,
                blockNumber: tx.blockNumber,
                timestamp: tx.timestamp,
            };
        } catch (error) {
            console.error('Failed to fetch transaction:', error);
            throw new Error('Failed to fetch transaction data: ' + error.message);
        }
    }

    /**
     * Verify anchor hash against blockchain data
     * @param {string} txHash - Transaction hash
     * @param {string} expectedAnchorHash - Expected anchor hash (with or without 0x prefix)
     * @returns {boolean} True if anchor hash matches
     */
    async verifyAnchorHash(txHash, expectedAnchorHash) {
        try {
            const txData = await this.getTransactionData(txHash);
            
            // Normalize both hashes (remove 0x prefix for comparison)
            const onChainData = txData.data.toLowerCase().replace('0x', '');
            const expected = expectedAnchorHash.toLowerCase().replace('0x', '');

            console.log('On-chain anchor hash:', onChainData);
            console.log('Computed anchor hash:', expected);
            console.log('Match:', onChainData === expected);

            return onChainData === expected;
        } catch (error) {
            console.error('Verification failed:', error);
            return false;
        }
    }

    /**
     * Get Etherscan URL for transaction
     * @param {string} txHash - Transaction hash
     * @returns {string} Etherscan URL
     */
    getEtherscanUrl(txHash) {
        return `https://sepolia.etherscan.io/tx/${txHash}`;
    }

    /**
     * Get current wallet address
     * @returns {string} Wallet address
     */
    async getWalletAddress() {
        if (!this.signer) {
            await this.connectWallet();
        }
        return await this.signer.getAddress();
    }
}

export default new BlockchainService();
