// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../interface/IStakingPool.sol";
import "../token/SXOToken.sol";
import "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/utils/ReentrancyGuardUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/utils/PausableUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/proxy/utils/UUPSUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";

contract StakingPoolManager is
    Initializable,
    AccessControlUpgradeable,
    ReentrancyGuardUpgradeable,
    PausableUpgradeable,
    UUPSUpgradeable
{
    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");
    SXOToken public rewardToken;

    uint256 public rewardPerBlock;
    uint256 public totalPoolWeight;

    mapping(address => bool) public isPool;
    mapping(address => uint256) public poolWeight;

    event PoolAdded(address indexed pool, uint256 weight);

    event PoolWeightUpdated(
        address indexed pool,
        uint256 oldWeight,
        uint256 newWeight
    );

    event RewardMinted(
        address indexed pool,
        address indexed to,
        uint256 amount
    );

    event ManagerPaused(address indexed operator);
    event ManagerUnpaused(address indexed operator);

    function initialize(address rewardToken_) external initializer {
        __AccessControl_init();
        __ReentrancyGuard_init();
        __Pausable_init();
        __UUPSUpgradeable_init();

        rewardToken = SXOToken(rewardToken_);

        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(OPERATOR_ROLE, msg.sender);
        _grantRole(MINTER_ROLE, msg.sender);
    }

    function _authorizeUpgrade(
        address
    ) internal override onlyRole(DEFAULT_ADMIN_ROLE) {}

    //新增 Pool
    function addPool(
        address pool,
        uint256 weight
    ) external onlyRole(DEFAULT_ADMIN_ROLE) {
        require(!isPool[pool], "Pool exists");
        require(weight > 0, "Invalid weight");

        isPool[pool] = true;
        poolWeight[pool] = weight;
        totalPoolWeight += weight;
        emit PoolAdded(pool, weight);
    }

    function setRewardPerBlock(uint256 value) external onlyRole(OPERATOR_ROLE) {
        rewardPerBlock = value;
    }

    //发放奖励
    function mintReward(
        address to,
        uint256 amount
    ) external nonReentrant whenNotPaused {
        require(isPool[msg.sender], "Caller not pool");
        if (amount > 0) {
            rewardToken.mint(to, amount);
            emit RewardMinted(msg.sender, to, amount);
        }
    }

    function massUpdatePools(address[] calldata pools) external {
        for (uint256 i = 0; i < pools.length; i++) {
            if (isPool[pools[i]]) {
                IStakingPool(pools[i]).updatePool();
            }
        }
    }

    //Pool 权重调整
    function setPoolWeight(
        address pool,
        uint256 newWeight
    ) external onlyRole(OPERATOR_ROLE) {
        require(isPool[pool], "Not pool");
        require(newWeight > 0, "Invalid weight");

        // 先结算奖励
        IStakingPool(pool).updatePool();
        uint256 old = poolWeight[pool];

        //  再改权重
        totalPoolWeight = totalPoolWeight - poolWeight[pool] + newWeight;

        poolWeight[pool] = newWeight;

        emit PoolWeightUpdated(pool, old, newWeight);
    }

    function pause() external onlyRole(DEFAULT_ADMIN_ROLE) {
        _pause();
        emit ManagerPaused(msg.sender);
    }

    function unpause() external onlyRole(DEFAULT_ADMIN_ROLE) {
        _unpause();
        emit ManagerUnpaused(msg.sender);
    }
}
