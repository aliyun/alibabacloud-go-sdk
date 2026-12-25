// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetaAgentTrialPurchaseStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMetaAgentTrialPurchaseStatusResponseBodyData) *GetMetaAgentTrialPurchaseStatusResponseBody
	GetData() *GetMetaAgentTrialPurchaseStatusResponseBodyData
	SetErrorCode(v string) *GetMetaAgentTrialPurchaseStatusResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetMetaAgentTrialPurchaseStatusResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *GetMetaAgentTrialPurchaseStatusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMetaAgentTrialPurchaseStatusResponseBody
	GetSuccess() *bool
}

type GetMetaAgentTrialPurchaseStatusResponseBody struct {
	// The historical purchase status of the trial package for the current Alibaba Cloud account, including expired and discontinued records. This does not indicate that the current entitlements are valid.
	Data *GetMetaAgentTrialPurchaseStatusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetMetaAgentTrialPurchaseStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMetaAgentTrialPurchaseStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) GetData() *GetMetaAgentTrialPurchaseStatusResponseBodyData {
	return s.Data
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) SetData(v *GetMetaAgentTrialPurchaseStatusResponseBodyData) *GetMetaAgentTrialPurchaseStatusResponseBody {
	s.Data = v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) SetErrorCode(v string) *GetMetaAgentTrialPurchaseStatusResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) SetErrorMessage(v string) *GetMetaAgentTrialPurchaseStatusResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) SetRequestId(v string) *GetMetaAgentTrialPurchaseStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) SetSuccess(v bool) *GetMetaAgentTrialPurchaseStatusResponseBody {
	s.Success = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMetaAgentTrialPurchaseStatusResponseBodyData struct {
	// Indicates whether a trial package has been purchased, including expired and discontinued records.
	//
	// example:
	//
	// true
	HasPurchasedTrialPackage *bool `json:"HasPurchasedTrialPackage,omitempty" xml:"HasPurchasedTrialPackage,omitempty"`
	// Indicates whether to remind associated instances to perform asset inventory. The value is true if a trial package has been purchased and the current tenant has no instances with a successful inventory.
	//
	// example:
	//
	// false
	ShouldShowInventoryReminder *bool `json:"ShouldShowInventoryReminder,omitempty" xml:"ShouldShowInventoryReminder,omitempty"`
}

func (s GetMetaAgentTrialPurchaseStatusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMetaAgentTrialPurchaseStatusResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBodyData) GetHasPurchasedTrialPackage() *bool {
	return s.HasPurchasedTrialPackage
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBodyData) GetShouldShowInventoryReminder() *bool {
	return s.ShouldShowInventoryReminder
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBodyData) SetHasPurchasedTrialPackage(v bool) *GetMetaAgentTrialPurchaseStatusResponseBodyData {
	s.HasPurchasedTrialPackage = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBodyData) SetShouldShowInventoryReminder(v bool) *GetMetaAgentTrialPurchaseStatusResponseBodyData {
	s.ShouldShowInventoryReminder = &v
	return s
}

func (s *GetMetaAgentTrialPurchaseStatusResponseBodyData) Validate() error {
	return dara.Validate(s)
}
