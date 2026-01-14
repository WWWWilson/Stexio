// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IStakingPool {
    function updatePool() external;

    function poolWeight() external view returns (uint256);
}
