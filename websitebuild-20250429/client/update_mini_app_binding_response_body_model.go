// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMiniAppBindingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateMiniAppBindingResponseBodyData) *UpdateMiniAppBindingResponseBody
	GetData() *UpdateMiniAppBindingResponseBodyData
	SetRequestId(v string) *UpdateMiniAppBindingResponseBody
	GetRequestId() *string
}

type UpdateMiniAppBindingResponseBody struct {
	// The request result.
	Data *UpdateMiniAppBindingResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 6C6B99AC-39EC-5350-874C-204128C905E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateMiniAppBindingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMiniAppBindingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateMiniAppBindingResponseBody) GetData() *UpdateMiniAppBindingResponseBodyData {
	return s.Data
}

func (s *UpdateMiniAppBindingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateMiniAppBindingResponseBody) SetData(v *UpdateMiniAppBindingResponseBodyData) *UpdateMiniAppBindingResponseBody {
	s.Data = v
	return s
}

func (s *UpdateMiniAppBindingResponseBody) SetRequestId(v string) *UpdateMiniAppBindingResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMiniAppBindingResponseBodyData struct {
	// The ID of the privacy statement draft associated with the current candidate.
	//
	// example:
	//
	// draft-123e4567-e89b-42d3-a456-426614174000
	PrivacyDraftId *string `json:"PrivacyDraftId,omitempty" xml:"PrivacyDraftId,omitempty"`
	// The version check value of the current privacy statement, which is used to check whether the corresponding privacy statement has changed upon confirmation.
	//
	// example:
	//
	// sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
	PrivacyRevision *string `json:"PrivacyRevision,omitempty" xml:"PrivacyRevision,omitempty"`
	// The readback status of the WeChat privacy statement. A value of READY indicates that the readback is ready.
	//
	// example:
	//
	// READY
	ReadbackStatus *string `json:"ReadbackStatus,omitempty" xml:"ReadbackStatus,omitempty"`
	// The incrementing revision number of the privacy statement draft.
	//
	// example:
	//
	// 2
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The processing status of the privacy statement draft. A value of CONFIRMED indicates that the draft is confirmed.
	//
	// example:
	//
	// CONFIRMED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateMiniAppBindingResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateMiniAppBindingResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateMiniAppBindingResponseBodyData) GetPrivacyDraftId() *string {
	return s.PrivacyDraftId
}

func (s *UpdateMiniAppBindingResponseBodyData) GetPrivacyRevision() *string {
	return s.PrivacyRevision
}

func (s *UpdateMiniAppBindingResponseBodyData) GetReadbackStatus() *string {
	return s.ReadbackStatus
}

func (s *UpdateMiniAppBindingResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateMiniAppBindingResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateMiniAppBindingResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateMiniAppBindingResponseBodyData) SetPrivacyDraftId(v string) *UpdateMiniAppBindingResponseBodyData {
	s.PrivacyDraftId = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) SetPrivacyRevision(v string) *UpdateMiniAppBindingResponseBodyData {
	s.PrivacyRevision = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) SetReadbackStatus(v string) *UpdateMiniAppBindingResponseBodyData {
	s.ReadbackStatus = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) SetRevision(v int64) *UpdateMiniAppBindingResponseBodyData {
	s.Revision = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) SetStatus(v string) *UpdateMiniAppBindingResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) SetSuccess(v bool) *UpdateMiniAppBindingResponseBodyData {
	s.Success = &v
	return s
}

func (s *UpdateMiniAppBindingResponseBodyData) Validate() error {
	return dara.Validate(s)
}
