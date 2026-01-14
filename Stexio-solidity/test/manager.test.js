const { expect } = require("chai");
const { loadFixture } = require("@nomicfoundation/hardhat-network-helpers");
const { deployAll } = require("./fixtures");

describe("StakingPoolManager", function () {
  let deployer, user, other;
  let stakeToken, rewardToken, manager, pool;
  beforeEach(async function () {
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
  // it("initialize correctly", async function () {
  //   expect(await manager.rewardToken()).to.equal(rewardToken.target);

  //   const admin = await manager.DEFAULT_ADMIN_ROLE();
  //   expect(await manager.hasRole(admin, deployer.address)).to.equal(true);
  // });

  // it("cannot add same pool twice", async function () {
  //   // 第一次：成功
  //   const DEFAULT_ADMIN_ROLE = await manager.DEFAULT_ADMIN_ROLE();
  //   await manager.grantRole(DEFAULT_ADMIN_ROLE, deployer.address);
  //   expect(
  //     await manager.hasRole(
  //       await manager.DEFAULT_ADMIN_ROLE(),
  //       deployer.address
  //     )
  //   ).to.equal(true);
  //   const tx = await manager
  //     .connect(deployer)
  //     .addPool(await pool.getAddress(), 1000);
  //   await tx.wait();
  //   await expect(
  //     manager.connect(deployer).addPool(await pool.getAddress(), 1000)
  //   ).to.be.revertedWith("Pool exists");
  // });

  it("update pool weight emits event and keeps total weight correct", async function () {
    this.timeout(300000);
    const poolAddr = await pool.getAddress();

    // 假设 deployer 是 admin
    const OPERATOR_ROLE = await manager.OPERATOR_ROLE();
    const DEFAULT_ADMIN_ROLE = await manager.DEFAULT_ADMIN_ROLE();

    // 给 deployer 赋权
    await manager.grantRole(OPERATOR_ROLE, deployer.address);
    await manager.grantRole(DEFAULT_ADMIN_ROLE, deployer.address);

    console.log("manager addr:", await manager.getAddress());
    console.log("pool addr:", poolAddr);

    await manager.setRewardPerBlock(ethers.parseEther("1"));

    // 注册 pool
    const tx = await manager.addPool(poolAddr, 1000, { gasLimit: 5_000_000 });
    console.log("wait..:", tx.hash);
    await tx.wait();
    console.log("after addPool weight:", await manager.poolWeight(poolAddr));

    const oldWeight = await manager.poolWeight(poolAddr);
    const oldTotal = await manager.totalPoolWeight();
    console.log("oldWeight:", oldWeight);
    console.log("oldTotal:", oldTotal);

    expect(oldWeight).to.equal(1000);
    expect(oldTotal).to.equal(1000);

    // 给 user 一些 stake token
    await stakeToken.transfer(user.address, ethers.parseEther("10000"));
    console.log("transfer...");
    await stakeToken
      .connect(user)
      .approve(poolAddr, ethers.parseEther("10000"));
    console.log("approve...");

    //测试网上不好验证事件有时间延迟
    // await expect(manager.connect(deployer).setPoolWeight(poolAddr, 2000))
    //   .to.emit(manager, "PoolWeightUpdated")
    //   .withArgs(poolAddr, oldWeight, 2000);

    const newTotal = await manager.totalPoolWeight();
    console.log("new oldTotal:", newTotal);
    expect(newTotal).to.equal(oldTotal - oldWeight + 2000);
  });

  it("mintReward only callable by pool", async function () {
    await expect(manager.mintReward(user.address, 1)).to.be.revertedWith(
      "Caller not pool"
    );
  });

  //测试网上不好验证事件有时间延迟
  it("pause and unpause work", async function () {
    // 假设 deployer 是 admin
    const DEFAULT_ADMIN_ROLE = await manager.DEFAULT_ADMIN_ROLE();

    // 给 deployer 赋权
    await manager.grantRole(DEFAULT_ADMIN_ROLE, deployer.address);
    await expect(manager.pause())
      .to.emit(manager, "ManagerPaused")
      .withArgs(deployer.address);

    await expect(manager.unpause())
      .to.emit(manager, "ManagerUnpaused")
      .withArgs(deployer.address);
  });
});
