package carbon_system

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"blockEmulator/core"
)

// MessageType 消息类型
type MessageType string

const (
	TransactionSubmitted MessageType = "transaction_submitted"
	TransactionApproved  MessageType = "transaction_approved"
	TransactionRejected  MessageType = "transaction_rejected"
	BlockGenerated       MessageType = "block_generated"
)

// Message 消息结构
type Message struct {
	ID        string                 `json:"id"`
	Type      MessageType            `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	From      string                 `json:"from"`
	Data      map[string]interface{} `json:"data"`
}

// MessageBroker 消息代理器
type MessageBroker struct {
	messageDir string
	mutex      sync.RWMutex
}

// NewMessageBroker 创建消息代理器
func NewMessageBroker() *MessageBroker {
	messageDir := filepath.Join(".", "carbon_messages")
	os.MkdirAll(messageDir, 0755)

	return &MessageBroker{
		messageDir: messageDir,
	}
}

// PublishTransaction 发布交易消息
func (mb *MessageBroker) PublishTransaction(tx *core.CarbonTransaction, from string) error {
	mb.mutex.Lock()
	defer mb.mutex.Unlock()

	message := Message{
		ID:        fmt.Sprintf("tx_%d", time.Now().UnixNano()),
		Type:      TransactionSubmitted,
		Timestamp: time.Now(),
		From:      from,
		Data: map[string]interface{}{
			"transaction_id": fmt.Sprintf("%x", tx.TxHash),
			"sender":         string(tx.Sender),
			"recipient":      string(tx.Recipient),
			"amount":         tx.CarbonAmount.String(),
			"reason":         tx.TradingReason,
			"tx_type":        tx.TxType,
			"expiry_time":    tx.ExpiryTime,
		},
	}

	return mb.writeMessage(message)
}

// PublishApproval 发布审批结果消息
func (mb *MessageBroker) PublishApproval(txID, sender, recipient, amount string, approved bool, approver string, reason string) error {
	mb.mutex.Lock()
	defer mb.mutex.Unlock()

	msgType := TransactionApproved
	if !approved {
		msgType = TransactionRejected
	}

	message := Message{
		ID:        fmt.Sprintf("approval_%d", time.Now().UnixNano()),
		Type:      msgType,
		Timestamp: time.Now(),
		From:      approver,
		Data: map[string]interface{}{
			"transaction_id": txID,
			"sender":         sender,
			"recipient":      recipient,
			"amount":         amount,
			"approved":       approved,
			"reason":         reason,
			"approval_time":  time.Now(),
		},
	}

	return mb.writeMessage(message)
}

// PublishBlock 发布区块生成消息
func (mb *MessageBroker) PublishBlock(blockHeight int, blockHash string, txCount int, approver string) error {
	mb.mutex.Lock()
	defer mb.mutex.Unlock()

	message := Message{
		ID:        fmt.Sprintf("block_%d", time.Now().UnixNano()),
		Type:      BlockGenerated,
		Timestamp: time.Now(),
		From:      approver,
		Data: map[string]interface{}{
			"block_height": blockHeight,
			"block_hash":   blockHash,
			"tx_count":     txCount,
			"timestamp":    time.Now(),
		},
	}

	return mb.writeMessage(message)
}

// GetNewMessages 获取新消息
func (mb *MessageBroker) GetNewMessages(lastCheck time.Time) ([]Message, error) {
	mb.mutex.RLock()
	defer mb.mutex.RUnlock()

	files, err := os.ReadDir(mb.messageDir)
	if err != nil {
		return nil, err
	}

	var messages []Message
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filePath := filepath.Join(mb.messageDir, file.Name())
		fileInfo, err := file.Info()
		if err != nil {
			continue
		}

		// 只读取在lastCheck之后创建的文件
		if fileInfo.ModTime().After(lastCheck) {
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue
			}

			var message Message
			if err := json.Unmarshal(data, &message); err != nil {
				continue
			}

			messages = append(messages, message)
		}
	}

	return messages, nil
}

// writeMessage 写入消息到文件
func (mb *MessageBroker) writeMessage(message Message) error {
	data, err := json.MarshalIndent(message, "", "  ")
	if err != nil {
		return err
	}

	filename := fmt.Sprintf("%s_%s.json", message.Type, message.ID)
	filePath := filepath.Join(mb.messageDir, filename)

	return os.WriteFile(filePath, data, 0644)
}

// CleanupOldMessages 清理旧消息（保留最近1小时的消息）
func (mb *MessageBroker) CleanupOldMessages() error {
	mb.mutex.Lock()
	defer mb.mutex.Unlock()

	files, err := os.ReadDir(mb.messageDir)
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-1 * time.Hour)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fileInfo, err := file.Info()
		if err != nil {
			continue
		}

		if fileInfo.ModTime().Before(cutoff) {
			filePath := filepath.Join(mb.messageDir, file.Name())
			os.Remove(filePath)
		}
	}

	return nil
}

// GetPendingTransactions 获取待审批交易
func (mb *MessageBroker) GetPendingTransactions() ([]Message, error) {
	mb.mutex.RLock()
	defer mb.mutex.RUnlock()

	files, err := os.ReadDir(mb.messageDir)
	if err != nil {
		return nil, err
	}

	var pendingTxs []Message
	approvedTxs := make(map[string]bool)

	// 首先找出所有已审批的交易
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filePath := filepath.Join(mb.messageDir, file.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var message Message
		if err := json.Unmarshal(data, &message); err != nil {
			continue
		}

		if message.Type == TransactionApproved || message.Type == TransactionRejected {
			if txID, ok := message.Data["transaction_id"].(string); ok {
				approvedTxs[txID] = true
			}
		}
	}

	// 然后找出所有未审批的交易
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filePath := filepath.Join(mb.messageDir, file.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var message Message
		if err := json.Unmarshal(data, &message); err != nil {
			continue
		}

		if message.Type == TransactionSubmitted {
			if txID, ok := message.Data["transaction_id"].(string); ok {
				if !approvedTxs[txID] {
					pendingTxs = append(pendingTxs, message)
				}
			}
		}
	}

	return pendingTxs, nil
}
