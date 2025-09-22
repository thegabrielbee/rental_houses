// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract RentalProperties {
    struct Property {
        uint256 id;
        uint256 blockChainId;
        string title;
        uint256 pricePerMonth;
        uint256 bedroomQty;
        uint256 squareMeters;
        string propertyType;
    }

    modifier onlyAllowedPropertyType(string memory propertyType) {
        bytes32 propertyTypeHash = keccak256(abi.encodePacked(propertyType));
        if (propertyTypeHash != keccak256(abi.encodePacked("home")) &&
            propertyTypeHash != keccak256(abi.encodePacked("apartment")))
        {
            revert("propertyType not allowed");
        }
        _;
    }

    Property[] public properties;

    event PropertyRegistered(uint256 indexed houseId, address indexed owner);

    function registerProperty(Property memory property) external onlyAllowedPropertyType(property.propertyType) {
        property.blockChainId = properties.length + 1;
        properties.push(property);
        emit PropertyRegistered(property.blockChainId, msg.sender);
    }
}