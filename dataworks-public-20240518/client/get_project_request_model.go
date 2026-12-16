// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetProjectRequest
	GetId() *int64
}

type GetProjectRequest struct {
	// The ID of the DataWorks workspace to query. You can obtain this ID from the `Id` parameter returned by the [CreateProject](https://api.aliyun.com/document/dataworks-public/2024-05-18/CreateProject) operation or the `PagingInfo.Projects[].Id` parameter returned by the [ListProjects](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjects) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s GetProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetProjectRequest) GoString() string {
	return s.String()
}

func (s *GetProjectRequest) GetId() *int64 {
	return s.Id
}

func (s *GetProjectRequest) SetId(v int64) *GetProjectRequest {
	s.Id = &v
	return s
}

func (s *GetProjectRequest) Validate() error {
	return dara.Validate(s)
}
