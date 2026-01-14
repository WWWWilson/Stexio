const { expect } = require("chai");
const { loadFixture } = require("@nomicfoundation/hardhat-network-helpers");
const { deployAll } = require("./fixtures");
console.log(">>> pool.test.js loaded");

describe("StakingPool", function () {
  let deployer, user, other;
  let stakeToken, rewardToken, manager, pool;
  beforeEach(async function () {
    console.log(">>> before start");
    this.timeout(120000); // 120s，部署 Upgradeable 需要时间
    // [deployer, user, other, stakeToken, rewardToken, manager, pool] =
    //   await loadFixture(deployFixture);
    const deployed = await deployAll();
    deployer = deployed.deployer;
    user = deployed.user;
    other = deployed.other;
    stakeToken = deployed.stakeToken;
    rewardToken = deployed.rewardToken;
    manager = deployed.manager;
    pool = deployed.pool;
  });
  it("deposit increases user amount", async function () {
    const amount = ethers.parseEther("10000");
    await stakeToken.transfer(user.address, amount);
    await stakeToken.connect(user).approve(pool.target, amount);

    await expect(pool.connect(user).deposit(amount))
      .to.emit(pool, "Deposit")
      .withArgs(user.address, amount);

    const info = await pool.userInfo(user.address);
    expect(info.amount).to.equal(amount);
  });

  it("deposit below minimum reverts", async function () {
    await expect(pool.connect(user).deposit(1)).to.be.reverted;
  });

  it("unstake locked before unlock", async function () {
    const amount = ethers.parseEther("10000");
    await stakeToken.transfer(user.address, amount);
    await stakeToken.connect(user).approve(pool.target, amount);
    await pool.connect(user).deposit(amount);
    await pool.connect(user).requestUnstake(amount);

    await expect(pool.connect(user).withdraw()).to.be.revertedWith("Locked");
  });

  it("withdraw after lock succeeds", async function () {
    const amount = ethers.parseEther("10000");
    await stakeToken.transfer(user.address, amount);
    await stakeToken.connect(user).approve(pool.target, amount);
    await pool.connect(user).deposit(amount);
    await pool.connect(user).requestUnstake(amount);

    await mineBlocks(200);

    await expect(pool.connect(user).withdraw()).to.emit(pool, "Withdraw");
  });

  it("claimReward mints reward", async function () {
    const poolAddr = await pool.getAddress();

    // 假设 deployer 是 admin
    const OPERATOR_ROLE = await manager.OPERATOR_ROLE();
    const DEFAULT_ADMIN_ROLE = await manager.DEFAULT_ADMIN_ROLE();
    const MINTER_ROLE = await rewardToken.MINTER_ROLE();

    // 给 deployer 赋权
    await manager.grantRole(OPERATOR_ROLE, deployer.address);
    await manager.grantRole(DEFAULT_ADMIN_ROLE, deployer.address);
    console.log("MINTER_ROLE:", MINTER_ROLE, typeof MINTER_ROLE);
    console.log("manager.target:", manager.target, typeof manager.target);
    await rewardToken.grantRole(MINTER_ROLE, manager.target);

    console.log("manager addr:", await manager.getAddress());
    console.log("pool addr:", poolAddr);

    await manager.setRewardPerBlock(ethers.parseEther("1"));

    // 注册 pool
    await manager.addPool(poolAddr, 10000);
    console.log("addPool:");

    const amount = ethers.parseEther("10000");
    await stakeToken.transfer(user.address, amount);
    await stakeToken.connect(user).approve(pool.target, amount);
    await pool.connect(user).deposit(amount);
    console.log("deposit:");
    await mineBlocks(200);

    await expect(pool.connect(user).claimReward()).to.emit(pool, "ClaimReward");
  });

  it("claimReward with zero reward reverts", async function () {
    await expect(pool.connect(user).claimReward()).to.be.revertedWith(
      "No reward"
    );
  });
});

async function mineBlocks(num) {
  for (let i = 0; i < num; i++) {
    await network.provider.send("evm_mine");
  }
}
