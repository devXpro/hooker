package handler

import (
	"net/http"

	"github.com/devxpro/hooker/internal/config"
	"github.com/devxpro/hooker/internal/executor"
	"github.com/devxpro/hooker/internal/logger"
	"github.com/gin-gonic/gin"
)

// WebhookHandler handles webhook requests
type WebhookHandler struct {
	config   *config.Config
	executor *executor.Executor
	logger   *logger.Logger
}

// New creates a new webhook handler
func New(cfg *config.Config, exec *executor.Executor, log *logger.Logger) *WebhookHandler {
	return &WebhookHandler{
		config:   cfg,
		executor: exec,
		logger:   log,
	}
}

// HandleWebhook processes webhook GET requests
func (h *WebhookHandler) HandleWebhook(c *gin.Context) {
	token := c.Param("token")

	// Extract query parameters
	params := make(map[string]string)
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	h.logger.LogWebhookRequest(token, params)

	// Find webhook configuration
	webhookConfig := h.config.FindWebhook(token)
	if webhookConfig == nil {
		h.logger.Error("Invalid token: %s", token)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "webhook not found",
		})
		return
	}

	// Validate command parameters
	if err := h.executor.ValidateCommand(webhookConfig.Command, params); err != nil {
		h.logger.Error("Command validation failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Execute command
	output, err := h.executor.Execute(webhookConfig.Command, params)
	
	if err != nil {
		h.logger.LogCommandExecution(webhookConfig.Command, false, output, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "command execution failed",
			"output": output,
		})
		return
	}

	h.logger.LogCommandExecution(webhookConfig.Command, true, output, nil)
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"output": output,
	})
}

// HandleHealth handles health check requests
func (h *WebhookHandler) HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

