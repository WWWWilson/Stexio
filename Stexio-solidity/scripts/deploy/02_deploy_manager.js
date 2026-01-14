const { ethers, upgrades } = require("hardhat");

async function main() {
  const Manager = await ethers.getContractFactory("StakingPoolManager");

  const manager = await upgrades.deployProxy(Manager, [process.env.SXO_TOKEN], {
    initializer: "initialize",
    kind: "uups",
  });

  await manager.waitForDeployment();

  console.log("Manager Proxy:", await manager.getAddress());
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
