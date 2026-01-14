const { ethers } = require("hardhat");

async function main() {
  const Pool = await ethers.getContractFactory("StakingPool");

  const pool = await Pool.deploy(
    process.env.STAKE_TOKEN, // IERC20 stakeToken
    process.env.MANAGER, // StakingPoolManager
    process.env.POOL_WEIGHT || "1000", // uint256 poolWeight
    process.env.MIN_DEPOSIT || ethers.parseEther("1").toString(),
    7200
  );

  await pool.waitForDeployment();

  console.log("StakingPool:", await pool.getAddress());
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
