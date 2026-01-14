const { ethers, upgrades } = require("hardhat");

async function deployAll() {
  const [deployer, user, other] = await ethers.getSigners();
  /* ===== Stake Token ===== */
  const ERC20Mock = await ethers.getContractFactory("ERC20Mock");
  const stakeToken = await ERC20Mock.deploy(
    "StakeToken",
    "STK",
    deployer.address,
    ethers.parseEther("100000000")
  );
  await stakeToken.waitForDeployment();
  const deployerAddress = await deployer.getAddress();
  const balance = await ethers.provider.getBalance(deployerAddress);
  console.log("deployer balance (ETH):", ethers.formatEther(balance));

  /* ===== Reward Token ===== */
  const SXO = await ethers.getContractFactory("SXOToken");
  const rewardToken = await upgrades.deployProxy(SXO, [deployer.address], {
    initializer: "initialize",
  });
  await rewardToken.waitForDeployment();
  console.log("RewardToken deployed at:", await rewardToken.getAddress());

  /* ===== Manager (UUPS) ===== */
  const Manager = await ethers.getContractFactory("StakingPoolManager");
  const rewardTokenAddress = await rewardToken.getAddress();
  console.log("rewardTokenAddress at:", rewardTokenAddress);
  const manager = await upgrades.deployProxy(Manager, [rewardTokenAddress], {
    initializer: "initialize",
    kind: "uups",
    txOverrides: {
      gasLimit: 10_000_000,
    },
  });
  await manager.waitForDeployment();
  console.log("Manager deployed at:", await manager.getAddress());

  // /* grant MINTER_ROLE to manager */
  // const rewardTokenAsAdmin = await rewardToken.connect(deployer);
  // const MINTER_ROLE = await rewardToken.MINTER_ROLE();
  // const DEFAULT_ADMIN_ROLE = await rewardToken.DEFAULT_ADMIN_ROLE();
  // const adminOfMinter = await rewardToken.getRoleAdmin(MINTER_ROLE);
  // // 给 deployer 赋权
  // const OPERATOR_ROLE = await manager.OPERATOR_ROLE();
  // await manager.grantRole(OPERATOR_ROLE, deployer.address);
  // await manager.grantRole(DEFAULT_ADMIN_ROLE, deployer.address);
  // console.log("grantRole success");

  /* ===== Pool ===== */
  const Pool = await ethers.getContractFactory("StakingPool");
  const pool = await Pool.deploy(
    stakeToken,
    manager,
    Number(process.env.POOL_WEIGHT),
    Number(process.env.MIN_DEPOSIT),
    72,
    { gasLimit: 15_000_000 }
  );
  console.log("StakingPool deploy success");
  // await pool.waitForDeployment();
  // await manager.addPool(pool.target, 1000);
  // await manager.setRewardPerBlock(ethers.parseEther("1"));

  // /* give user stake token */
  // await stakeToken.transfer(user.address, ethers.parseEther("1000"));
  // console.log("transfer success");

  return {
    deployer,
    user,
    other,
    stakeToken,
    rewardToken,
    manager,
    pool,
  };
}

module.exports = { deployAll };
