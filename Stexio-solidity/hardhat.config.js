require("dotenv").config();
require("@nomicfoundation/hardhat-toolbox");
require("@openzeppelin/hardhat-upgrades");

/** @type import('hardhat/config').HardhatUserConfig */
module.exports = {
  solidity: "0.8.28",
  settings: {
    optimizer: {
      enabled: true,
      runs: 200,
    },
    viaIR: false,
  },

  defaultNetwork: "hardhat",

  networks: {
    hardhat: {
      chainId: 31337,

      /**
       * 主网 fork（企业级测试必备）使用时卡着不动，暂时不用
       */
      // forking: process.env.MAINNET_RPC_URL
      //   ? {
      //       url: process.env.MAINNET_RPC_URL,
      //       blockNumber: 19800000, // 固定区块，确保测试可复现
      //     }
      //   : undefined,
    },

    sepolia: {
      url: process.env.SEPOLIA_RPC_URL || "",
      accounts: process.env.DEPLOYER_PRIVATE_KEY
        ? [process.env.DEPLOYER_PRIVATE_KEY, process.env.DEPLOYER_PRIVATE_KEY1]
        : [],
      chainId: 11155111,
    },

    mainnet: {
      url: process.env.MAINNET_RPC_URL || "",
      accounts: process.env.DEPLOYER_PRIVATE_KEY
        ? [process.env.DEPLOYER_PRIVATE_KEY]
        : [],
      chainId: 1,
    },
  },
};
