package controllers

import (
	"fmt"
	"log"

	"github.com/VH288/messaging-app/app/repository"
	"github.com/VH288/messaging-app/pkg/response"
	"github.com/gofiber/fiber/v2"
	"go.elastic.co/apm"
)

func GetHistory(ctx *fiber.Ctx) error {
	span, spanCtx := apm.StartSpan(ctx.Context(), "GetHistory", "controller")
	defer span.End()
	resp, err := repository.GetAllMessage(spanCtx)
	if err != nil {
		errResponse := fmt.Errorf("failed to get message history: %v", err)
		log.Println(errResponse)
		return response.SendFailureResponse(ctx, fiber.StatusInternalServerError, "something wrong within the system", nil)
	}
	return response.SendSuccessResponse(ctx, resp)
}
