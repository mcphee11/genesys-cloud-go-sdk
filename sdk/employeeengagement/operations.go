package employeeengagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteEmployeeengagementCelebration: Deletes a celebration
func DeleteEmployeeengagementCelebration(
	ctx context.Context,
	c *client.Client,
	celebrationId string,
) error {
	path := "/api/v2/employeeengagement/celebrations/{celebrationId}"
	path = strings.ReplaceAll(path, "{"+"celebrationId"+"}", url.PathEscape(fmt.Sprint(celebrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetEmployeeengagementCelebrations: Get all celebrations
func GetEmployeeengagementCelebrations(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*GetCelebrationListing, error) {
	path := "/api/v2/employeeengagement/celebrations"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *GetCelebrationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeengagementRecognition: Gets a single recognition
func GetEmployeeengagementRecognition(
	ctx context.Context,
	c *client.Client,
	recognitionId string,
) (*Recognition, error) {
	path := "/api/v2/employeeengagement/recognitions/{recognitionId}"
	path = strings.ReplaceAll(path, "{"+"recognitionId"+"}", url.PathEscape(fmt.Sprint(recognitionId)))

	query := url.Values{}
	var out *Recognition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeengagementRecognitions: Gets sent recognitions
func GetEmployeeengagementRecognitions(
	ctx context.Context,
	c *client.Client,
	direction string,
	recipient string,
	dateStart string,
	dateEnd string,
	pageSize int,
	pageNumber int,
) (*Recognitions, error) {
	path := "/api/v2/employeeengagement/recognitions"

	query := url.Values{}
	if direction != "" {
		query.Set("direction", direction)
	}
	if recipient != "" {
		query.Set("recipient", recipient)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *Recognitions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchEmployeeengagementCelebration: Set a state for a celebration
func PatchEmployeeengagementCelebration(
	ctx context.Context,
	c *client.Client,
	celebrationId string,
	body *CelebrationStateParam,
) error {
	path := "/api/v2/employeeengagement/celebrations/{celebrationId}"
	path = strings.ReplaceAll(path, "{"+"celebrationId"+"}", url.PathEscape(fmt.Sprint(celebrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostEmployeeengagementRecognitions: Creates a recognition
func PostEmployeeengagementRecognitions(
	ctx context.Context,
	c *client.Client,
	body *CreateRecognition,
) (*RecognitionBase, error) {
	path := "/api/v2/employeeengagement/recognitions"

	query := url.Values{}
	var out *RecognitionBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
