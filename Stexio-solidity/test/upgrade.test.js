const { expect } = require("chai");
const { loadFixture } = require("@nomicfoundation/hardhat-network-helpers");
const { deployFixture } = require("./testfixtures");
const { upgrades, ethers } = require("hardhat");

describe("UUPS Upgrade", function () {
  it("upgrade keeps state", async function () {
    const { manager } = await loadFixture(deployFixture);

    const before = await manager.rewardPerBlock();

    const ManagerV2 = await ethers.getContractFactory("StakingPoolManager");

    const upgraded = await upgrades.upgradeProxy(manager.target, ManagerV2);

    const after = await upgraded.rewardPerBlock();
    expect(after).to.equal(before);
  });
});
