// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";

contract PRAEscrow is Ownable, ReentrancyGuard {
    IERC20 public praToken;

    enum TradeStatus {
        Pending,
        Paid,
        Completed,
        Cancelled
    }

    struct Trade {
        uint256 id;
        address buyer;
        address seller;
        uint256 praAmount;
        uint256 irrAmount;
        TradeStatus status;
        uint256 createdAt;
        uint256 paidAt;
        uint256 completedAt;
    }

    uint256 public tradeCounter;
    mapping(uint256 => Trade) public trades;
    mapping(address => uint256[]) public userTrades;

    event TradeCreated(uint256 indexed tradeId, address indexed buyer, address indexed seller, uint256 praAmount, uint256 irrAmount);
    event PaymentConfirmed(uint256 indexed tradeId, address indexed buyer);
    event TradeCompleted(uint256 indexed tradeId, address indexed seller);
    event TradeCancelled(uint256 indexed tradeId);

    constructor(address _praToken) {
        require(_praToken != address(0), "invalid token address");
        praToken = IERC20(_praToken);
    }

    function createTrade(uint256 _praAmount, uint256 _irrAmount) external nonReentrant {
        require(_praAmount > 0, "PRA amount must be greater than zero");
        require(_irrAmount > 0, "IRR amount must be greater than zero");
        require(praToken.transferFrom(msg.sender, address(this), _praAmount), "token transfer failed");

        tradeCounter++;
        trades[tradeCounter] = Trade({
            id: tradeCounter,
            buyer: address(0),
            seller: msg.sender,
            praAmount: _praAmount,
            irrAmount: _irrAmount,
            status: TradeStatus.Pending,
            createdAt: block.timestamp,
            paidAt: 0,
            completedAt: 0
        });

        userTrades[msg.sender].push(tradeCounter);
        emit TradeCreated(tradeCounter, address(0), msg.sender, _praAmount, _irrAmount);
    }

    function acceptTrade(uint256 _tradeId) external nonReentrant {
        Trade storage trade = trades[_tradeId];
        require(trade.status == TradeStatus.Pending, "trade is not pending");
        require(trade.buyer == address(0), "trade already has buyer");
        require(trade.seller != msg.sender, "seller cannot be buyer");

        trade.buyer = msg.sender;
        trade.status = TradeStatus.Paid;
        trade.paidAt = block.timestamp;

        userTrades[msg.sender].push(_tradeId);
        emit PaymentConfirmed(_tradeId, msg.sender);
    }

    function confirmPaymentAndRelease(uint256 _tradeId) external onlyOwner nonReentrant {
        Trade storage trade = trades[_tradeId];
        require(trade.status == TradeStatus.Paid, "trade is not paid");
        require(trade.buyer != address(0), "buyer not assigned");
        require(praToken.transfer(trade.buyer, trade.praAmount), "release failed");

        trade.status = TradeStatus.Completed;
        trade.completedAt = block.timestamp;
        emit TradeCompleted(_tradeId, trade.seller);
    }

    function cancelTrade(uint256 _tradeId) external nonReentrant {
        Trade storage trade = trades[_tradeId];
        require(trade.status == TradeStatus.Pending, "trade cannot be cancelled");
        require(msg.sender == trade.seller, "only seller can cancel");
        require(praToken.transfer(trade.seller, trade.praAmount), "refund failed");

        trade.status = TradeStatus.Cancelled;
        emit TradeCancelled(_tradeId);
    }

    function getTrade(uint256 _tradeId) external view returns (Trade memory) {
        return trades[_tradeId];
    }

    function getUserTrades(address _user) external view returns (uint256[] memory) {
        return userTrades[_user];
    }
}
