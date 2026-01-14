const { ethers } = require("hardhat");

async function main() {
  const SXO = await ethers.getContractFactory("SXOToken");

  const sxo = await SXO.deploy();
  await sxo.waitForDeployment();

  console.log("SXOToken:", await sxo.getAddress());
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
