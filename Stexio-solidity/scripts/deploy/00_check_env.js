const required = ["DEPLOYER_PRIVATE_KEY", "STAKE_TOKEN", "MANAGER"];

async function main() {
  for (const k of required) {
    if (!process.env[k]) {
      throw new Error(`Missing env: ${k}`);
    }
  }

  console.log("Environment OK");
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
