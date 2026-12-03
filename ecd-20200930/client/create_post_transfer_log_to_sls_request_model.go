// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePostTransferLogToSlsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExistedProjectName(v string) *CreatePostTransferLogToSlsRequest
	GetExistedProjectName() *string
	SetProjectName(v string) *CreatePostTransferLogToSlsRequest
	GetProjectName() *string
	SetSlsRegionId(v string) *CreatePostTransferLogToSlsRequest
	GetSlsRegionId() *string
	SetTtl(v int32) *CreatePostTransferLogToSlsRequest
	GetTtl() *int32
}

type CreatePostTransferLogToSlsRequest struct {
	// The name of the existing Simple Log Service project referenced in the configuration.
	//
	// example:
	//
	// ali-test-project
	ExistedProjectName *string `json:"ExistedProjectName,omitempty" xml:"ExistedProjectName,omitempty"`
	// The name of the Simple Log Service project specified in the file transfer log delivery configuration.
	//
	// example:
	//
	// ali-test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The region ID of the Simple Log Service project that receives file transfer logs.
	//
	// example:
	//
	// cn-hangzhou
	SlsRegionId *string `json:"SlsRegionId,omitempty" xml:"SlsRegionId,omitempty"`
	// The retention period of file transfer logs in Simple Log Service, in days.
	//
	// example:
	//
	// 30
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
}

func (s CreatePostTransferLogToSlsRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePostTransferLogToSlsRequest) GoString() string {
	return s.String()
}

func (s *CreatePostTransferLogToSlsRequest) GetExistedProjectName() *string {
	return s.ExistedProjectName
}

func (s *CreatePostTransferLogToSlsRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreatePostTransferLogToSlsRequest) GetSlsRegionId() *string {
	return s.SlsRegionId
}

func (s *CreatePostTransferLogToSlsRequest) GetTtl() *int32 {
	return s.Ttl
}

func (s *CreatePostTransferLogToSlsRequest) SetExistedProjectName(v string) *CreatePostTransferLogToSlsRequest {
	s.ExistedProjectName = &v
	return s
}

func (s *CreatePostTransferLogToSlsRequest) SetProjectName(v string) *CreatePostTransferLogToSlsRequest {
	s.ProjectName = &v
	return s
}

func (s *CreatePostTransferLogToSlsRequest) SetSlsRegionId(v string) *CreatePostTransferLogToSlsRequest {
	s.SlsRegionId = &v
	return s
}

func (s *CreatePostTransferLogToSlsRequest) SetTtl(v int32) *CreatePostTransferLogToSlsRequest {
	s.Ttl = &v
	return s
}

func (s *CreatePostTransferLogToSlsRequest) Validate() error {
	return dara.Validate(s)
}
