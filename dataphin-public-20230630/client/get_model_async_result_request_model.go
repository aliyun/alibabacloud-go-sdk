// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelAsyncResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *GetModelAsyncResultRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetModelAsyncResultRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetModelAsyncResultRequest
	GetProjectId() *int64
	SetSubmissionId(v string) *GetModelAsyncResultRequest
	GetSubmissionId() *string
}

type GetModelAsyncResultRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operating user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. Use the ProjectId from when the submission, offline operation, or deletion was initiated. Retain this value even if the object has been deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Required. Pass the string returned by the submission, offline operation, or deletion exactly as is, such as S_12345 or T_12345. Retain the prefix and underscore. Do not extract only the numeric part, and do not pass ModelId, RequestId, or the approval ticket ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// S_7357552796680960
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s GetModelAsyncResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultRequest) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetModelAsyncResultRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetModelAsyncResultRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetModelAsyncResultRequest) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *GetModelAsyncResultRequest) SetOpTenantId(v int64) *GetModelAsyncResultRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetModelAsyncResultRequest) SetOpUserId(v string) *GetModelAsyncResultRequest {
	s.OpUserId = &v
	return s
}

func (s *GetModelAsyncResultRequest) SetProjectId(v int64) *GetModelAsyncResultRequest {
	s.ProjectId = &v
	return s
}

func (s *GetModelAsyncResultRequest) SetSubmissionId(v string) *GetModelAsyncResultRequest {
	s.SubmissionId = &v
	return s
}

func (s *GetModelAsyncResultRequest) Validate() error {
	return dara.Validate(s)
}
