// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

library RewardMath {
    uint256 internal constant ACC_PRECISION = 1e18;

    function pendingReward(
        uint256 userAmount,
        uint256 accPerShare,
        uint256 rewardDebt
    ) internal pure returns (uint256) {
        return (userAmount * accPerShare) / ACC_PRECISION - rewardDebt;
    }
}

//独立模块计算奖励，避免逻辑分散，未来支持多奖励代币直接复用。
