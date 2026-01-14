Stexio/
├─ contracts/
│ ├─ token/
│ │ └─ SXOToken.sol # SXO ERC20 奖励代币
│ ├─ library/
│ │ └─ RewardMath.sol # 奖励计算库
│ ├─ pool/
│ │ └─ StakingPool.sol # 单池质押逻辑
│ ├─ manager/
│ │ └─ StakingPoolManager.sol # 多池管理、添加/更新池、暂停/升级
│ └─ interface/
│ │ └─ IStakingPool.sol # 单池接口定义
│
├─ scripts/ # 部署脚本
├─ test/ # 测试用例
├─ hardhat.config.js / foundry.toml
