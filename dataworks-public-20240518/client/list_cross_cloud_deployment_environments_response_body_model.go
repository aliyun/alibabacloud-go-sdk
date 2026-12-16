// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentEnvironmentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossCloudDeploymentEnvironmentsResponseBodyData) *ListCrossCloudDeploymentEnvironmentsResponseBody
	GetData() *ListCrossCloudDeploymentEnvironmentsResponseBodyData
	SetRequestId(v string) *ListCrossCloudDeploymentEnvironmentsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCrossCloudDeploymentEnvironmentsResponseBody
	GetSuccess() *bool
}

type ListCrossCloudDeploymentEnvironmentsResponseBody struct {
	// The response data.
	Data *ListCrossCloudDeploymentEnvironmentsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) GetData() *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	return s.Data
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) SetData(v *ListCrossCloudDeploymentEnvironmentsResponseBodyData) *ListCrossCloudDeploymentEnvironmentsResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) SetRequestId(v string) *ListCrossCloudDeploymentEnvironmentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) SetSuccess(v bool) *ListCrossCloudDeploymentEnvironmentsResponseBody {
	s.Success = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossCloudDeploymentEnvironmentsResponseBodyData struct {
	// The cross-cloud deployment environments.
	DeploymentEnvironments []*ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments `json:"DeploymentEnvironments,omitempty" xml:"DeploymentEnvironments,omitempty" type:"Repeated"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) GetDeploymentEnvironments() []*ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments {
	return s.DeploymentEnvironments
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) SetDeploymentEnvironments(v []*ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	s.DeploymentEnvironments = v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) SetPageNumber(v int32) *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) SetPageSize(v int32) *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) SetRequestId(v string) *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) SetTotalCount(v int32) *ListCrossCloudDeploymentEnvironmentsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyData) Validate() error {
	if s.DeploymentEnvironments != nil {
		for _, item := range s.DeploymentEnvironments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments struct {
	// The ID of the cross-cloud deployment environment.
	//
	// example:
	//
	// 101
	DeploymentEnvironmentId *int64 `json:"DeploymentEnvironmentId,omitempty" xml:"DeploymentEnvironmentId,omitempty"`
	// The name of the deployment environment.
	//
	// example:
	//
	// SIT to UAT
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the environment. Only enabled environments are returned.
	//
	// example:
	//
	// Enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) GetDeploymentEnvironmentId() *int64 {
	return s.DeploymentEnvironmentId
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) GetName() *string {
	return s.Name
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) GetStatus() *string {
	return s.Status
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) SetDeploymentEnvironmentId(v int64) *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments {
	s.DeploymentEnvironmentId = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) SetName(v string) *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments {
	s.Name = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) SetStatus(v string) *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments {
	s.Status = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponseBodyDataDeploymentEnvironments) Validate() error {
	return dara.Validate(s)
}
