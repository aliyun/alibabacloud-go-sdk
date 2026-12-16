// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentCandidatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossCloudDeploymentCandidatesResponseBodyData) *ListCrossCloudDeploymentCandidatesResponseBody
	GetData() *ListCrossCloudDeploymentCandidatesResponseBodyData
	SetRequestId(v string) *ListCrossCloudDeploymentCandidatesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCrossCloudDeploymentCandidatesResponseBody
	GetSuccess() *bool
}

type ListCrossCloudDeploymentCandidatesResponseBody struct {
	// The response data.
	Data *ListCrossCloudDeploymentCandidatesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCrossCloudDeploymentCandidatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentCandidatesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) GetData() *ListCrossCloudDeploymentCandidatesResponseBodyData {
	return s.Data
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) SetData(v *ListCrossCloudDeploymentCandidatesResponseBodyData) *ListCrossCloudDeploymentCandidatesResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) SetRequestId(v string) *ListCrossCloudDeploymentCandidatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) SetSuccess(v bool) *ListCrossCloudDeploymentCandidatesResponseBody {
	s.Success = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossCloudDeploymentCandidatesResponseBodyData struct {
	// The cross-cloud deployment candidates.
	DeploymentCandidates []*ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates `json:"DeploymentCandidates,omitempty" xml:"DeploymentCandidates,omitempty" type:"Repeated"`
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
	// The total number of matching records.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCrossCloudDeploymentCandidatesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentCandidatesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) GetDeploymentCandidates() []*ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates {
	return s.DeploymentCandidates
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) SetDeploymentCandidates(v []*ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) *ListCrossCloudDeploymentCandidatesResponseBodyData {
	s.DeploymentCandidates = v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) SetPageNumber(v int32) *ListCrossCloudDeploymentCandidatesResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) SetPageSize(v int32) *ListCrossCloudDeploymentCandidatesResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) SetRequestId(v string) *ListCrossCloudDeploymentCandidatesResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) SetTotalCount(v int32) *ListCrossCloudDeploymentCandidatesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyData) Validate() error {
	if s.DeploymentCandidates != nil {
		for _, item := range s.DeploymentCandidates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates struct {
	// The ID of the object in the source workspace.
	//
	// example:
	//
	// 8600000000000000001
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The name of the object.
	//
	// example:
	//
	// Premium statistics
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The registered name of the node type.
	//
	// example:
	//
	// ODPS_SQL
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// The source publish baseline version at the time of the query.
	//
	// example:
	//
	// 7
	ObjectVersion *string `json:"ObjectVersion,omitempty" xml:"ObjectVersion,omitempty"`
}

func (s ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) GetObjectName() *string {
	return s.ObjectName
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) GetObjectVersion() *string {
	return s.ObjectVersion
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) SetObjectId(v string) *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates {
	s.ObjectId = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) SetObjectName(v string) *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates {
	s.ObjectName = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) SetObjectType(v string) *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates {
	s.ObjectType = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) SetObjectVersion(v string) *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates {
	s.ObjectVersion = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponseBodyDataDeploymentCandidates) Validate() error {
	return dara.Validate(s)
}
