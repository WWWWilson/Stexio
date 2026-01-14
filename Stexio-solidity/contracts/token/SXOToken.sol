// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts-upgradeable/token/ERC20/ERC20Upgradeable.sol";
import "@openzeppelin/contracts-upgradeable/access/AccessControlUpgradeable.sol";
import "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";

contract SXOToken is Initializable, ERC20Upgradeable, AccessControlUpgradeable {
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");

    function initialize(address admin) public initializer {
        __AccessControl_init();
        __ERC20_init("SXOToken", "SXO");
        // 设置角色管理员
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        // 关键：显式指定 MINTER_ROLE 的管理员
        _setRoleAdmin(MINTER_ROLE, DEFAULT_ADMIN_ROLE);
        // 设置初始管理员
        _grantRole(MINTER_ROLE, admin);
    }

    function mint(address to, uint256 amount) external onlyRole(MINTER_ROLE) {
        _mint(to, amount);
    }
}
