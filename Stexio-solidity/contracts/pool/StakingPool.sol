// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../library/RewardMath.sol";
import "../manager/StakingPoolManager.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";
import "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract StakingPool is ReentrancyGuard, Pausable {
    using RewardMath for uint256;

    struct UserInfo {
        uint256 amount;
        uint256 rewardDebt;
        uint256 pendingUnstake;
        uint256 unstakeBlock;
    }

    IERC20 public immutable stakeToken;
    StakingPoolManager public immutable manager;

    uint256 public immutable poolWeight;
    uint256 public immutable minDepositAmount;
    uint256 public immutable unstakeLockedBlocks;

    uint256 public totalStaked;
    uint256 public accRewardPerShare;
    uint256 public lastRewardBlock;

    mapping(address => UserInfo) public userInfo;

    event Deposit(address indexed user, uint256 amount);

    event RequestUnstake(address indexed user, uint256 amount);

    event Withdraw(address indexed user, uint256 amount);

    event ClaimReward(address indexed user, uint256 amount);

    event PoolUpdated(uint256 lastRewardBlock, uint256 accRewardPerShare);

    constructor(
        IERC20 _stakeToken,
        StakingPoolManager _manager,
        uint256 _poolWeight,
        uint256 _minDepositAmount,
        uint256 _unstakeLockedBlocks
    ) {
        stakeToken = _stakeToken;
        manager = _manager;
        poolWeight = _poolWeight;
        minDepositAmount = _minDepositAmount;
        unstakeLockedBlocks = _unstakeLockedBlocks;
        lastRewardBlock = block.number;
    }

    /* ---------- Reward Logic ---------- */

    function updatePool() public {
        if (block.number <= lastRewardBlock) return;

        if (totalStaked == 0 || manager.totalPoolWeight() == 0) {
            lastRewardBlock = block.number;
            return;
        }

        uint256 multiplier = block.number - lastRewardBlock;
        uint256 poolReward = (multiplier *
            manager.rewardPerBlock() *
            manager.poolWeight(address(this))) / manager.totalPoolWeight();

        accRewardPerShare += (poolReward * 1e18) / totalStaked;
        lastRewardBlock = block.number;
        emit PoolUpdated(lastRewardBlock, accRewardPerShare);
    }

    /* ---------- User Actions ---------- */

    //质押
    function deposit(uint256 amount) external nonReentrant whenNotPaused {
        require(amount >= minDepositAmount, "Below minimum");

        UserInfo storage user = userInfo[msg.sender];
        updatePool();

        uint256 pending = RewardMath.pendingReward(
            user.amount,
            accRewardPerShare,
            user.rewardDebt
        );

        if (pending > 0) {
            manager.mintReward(msg.sender, pending);
        }
        user.amount += amount;
        totalStaked += amount;
        user.rewardDebt = (user.amount * accRewardPerShare) / 1e18;
        stakeToken.transferFrom(msg.sender, address(this), amount);
        emit Deposit(msg.sender, amount);
    }

    //申请解除质押
    function requestUnstake(
        uint256 amount
    ) external nonReentrant whenNotPaused {
        UserInfo storage user = userInfo[msg.sender];
        require(user.amount >= amount, "Insufficient");

        updatePool();

        uint256 pending = RewardMath.pendingReward(
            user.amount,
            accRewardPerShare,
            user.rewardDebt
        );

        if (pending > 0) {
            manager.mintReward(msg.sender, pending);
        }

        user.amount -= amount;
        totalStaked -= amount;

        user.pendingUnstake += amount;
        user.unstakeBlock = block.number;
        user.rewardDebt = (user.amount * accRewardPerShare) / 1e18;
        emit RequestUnstake(msg.sender, amount);
    }

    //提现
    function withdraw() external nonReentrant whenNotPaused {
        UserInfo storage user = userInfo[msg.sender];
        require(user.pendingUnstake > 0, "Nothing");
        require(
            block.number >= user.unstakeBlock + unstakeLockedBlocks,
            "Locked"
        );

        uint256 amount = user.pendingUnstake;
        user.pendingUnstake = 0;

        stakeToken.transfer(msg.sender, amount);
        emit Withdraw(msg.sender, amount);
    }

    //领取奖励
    function claimReward() external nonReentrant whenNotPaused {
        UserInfo storage user = userInfo[msg.sender];
        updatePool();

        uint256 pending = RewardMath.pendingReward(
            user.amount,
            accRewardPerShare,
            user.rewardDebt
        );

        require(pending > 0, "No reward");

        user.rewardDebt = (user.amount * accRewardPerShare) / 1e18;
        manager.mintReward(msg.sender, pending);
        emit ClaimReward(msg.sender, pending);
    }
}
