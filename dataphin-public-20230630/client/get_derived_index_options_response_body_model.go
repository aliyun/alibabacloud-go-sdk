// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexOptionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetDerivedIndexOptionsResponseBody
	GetCode() *string
	SetData(v *GetDerivedIndexOptionsResponseBodyData) *GetDerivedIndexOptionsResponseBody
	GetData() *GetDerivedIndexOptionsResponseBodyData
	SetHttpStatusCode(v int32) *GetDerivedIndexOptionsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetDerivedIndexOptionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetDerivedIndexOptionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetDerivedIndexOptionsResponseBody
	GetSuccess() *bool
}

type GetDerivedIndexOptionsResponseBody struct {
	// The result code of the request. If the request fails, check this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The available options for creating a derived metric under the current atomic metric and statistical period.
	Data *GetDerivedIndexOptionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check this message together with Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetDerivedIndexOptionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBody) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetDerivedIndexOptionsResponseBody) GetData() *GetDerivedIndexOptionsResponseBodyData {
	return s.Data
}

func (s *GetDerivedIndexOptionsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetDerivedIndexOptionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetDerivedIndexOptionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDerivedIndexOptionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetDerivedIndexOptionsResponseBody) SetCode(v string) *GetDerivedIndexOptionsResponseBody {
	s.Code = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) SetData(v *GetDerivedIndexOptionsResponseBodyData) *GetDerivedIndexOptionsResponseBody {
	s.Data = v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) SetHttpStatusCode(v int32) *GetDerivedIndexOptionsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) SetMessage(v string) *GetDerivedIndexOptionsResponseBody {
	s.Message = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) SetRequestId(v string) *GetDerivedIndexOptionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) SetSuccess(v bool) *GetDerivedIndexOptionsResponseBody {
	s.Success = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDerivedIndexOptionsResponseBodyData struct {
	// The candidate items grouped by source atomic metric. A native atomic metric corresponds to itself. A derived atomic metric must be configured separately for each source. Do not reuse candidate items across sources.
	Parents []*GetDerivedIndexOptionsResponseBodyDataParents `json:"Parents,omitempty" xml:"Parents,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexOptionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBodyData) GetParents() []*GetDerivedIndexOptionsResponseBodyDataParents {
	return s.Parents
}

func (s *GetDerivedIndexOptionsResponseBodyData) SetParents(v []*GetDerivedIndexOptionsResponseBodyDataParents) *GetDerivedIndexOptionsResponseBodyData {
	s.Parents = v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyData) Validate() error {
	if s.Parents != nil {
		for _, item := range s.Parents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDerivedIndexOptionsResponseBodyDataParents struct {
	// The ID of the source atomic metric in this group. Specify this value in Parents[].AtomicIndexId when creating or updating a derived metric. The source ID of a derived atomic metric may differ from the query input parameter.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// The available business conditions for this source. Select at most one condition when filtering is required. If the list is empty, omit BizConditionId for this source.
	BizConditions []*GetDerivedIndexOptionsResponseBodyDataParentsBizConditions `json:"BizConditions,omitempty" xml:"BizConditions,omitempty" type:"Repeated"`
	// The available dimensions and statistical paths for this source. You do not need to select a dimension for full-table statistics. The dimensions and roles selected for each source must be consistent.
	Dimensions []*GetDerivedIndexOptionsResponseBodyDataParentsDimensions `json:"Dimensions,omitempty" xml:"Dimensions,omitempty" type:"Repeated"`
	// The Chinese name of the source atomic metric.
	//
	// example:
	//
	// Edit c21c3ac0aa
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The English name of the source atomic metric.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetDerivedIndexOptionsResponseBodyDataParents) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBodyDataParents) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) GetBizConditions() []*GetDerivedIndexOptionsResponseBodyDataParentsBizConditions {
	return s.BizConditions
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) GetDimensions() []*GetDerivedIndexOptionsResponseBodyDataParentsDimensions {
	return s.Dimensions
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) SetAtomicIndexId(v int64) *GetDerivedIndexOptionsResponseBodyDataParents {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) SetBizConditions(v []*GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) *GetDerivedIndexOptionsResponseBodyDataParents {
	s.BizConditions = v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) SetDimensions(v []*GetDerivedIndexOptionsResponseBodyDataParentsDimensions) *GetDerivedIndexOptionsResponseBodyDataParents {
	s.Dimensions = v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) SetDisplayName(v string) *GetDerivedIndexOptionsResponseBodyDataParents {
	s.DisplayName = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) SetName(v string) *GetDerivedIndexOptionsResponseBodyDataParents {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParents) Validate() error {
	if s.BizConditions != nil {
		for _, item := range s.BizConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Dimensions != nil {
		for _, item := range s.Dimensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDerivedIndexOptionsResponseBodyDataParentsBizConditions struct {
	// The ID of the business condition in this group. Specify this value in BizConditionId of the corresponding Parents element.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The Chinese name of the business condition.
	//
	// example:
	//
	// Edit c21c3ac0ax
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The English name of the business condition.
	//
	// example:
	//
	// c21c3ac0ax
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) SetBizConditionId(v int64) *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions {
	s.BizConditionId = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) SetDisplayName(v string) *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions {
	s.DisplayName = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) SetName(v string) *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsBizConditions) Validate() error {
	return dara.Validate(s)
}

type GetDerivedIndexOptionsResponseBodyDataParentsDimensions struct {
	// The Chinese name of the dimension.
	//
	// example:
	//
	// Joint debugging c21c3ac0an
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The model ID of the candidate dimension. Use this ID together with the selected path and role under this dimension.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The English name of the dimension.
	//
	// example:
	//
	// dim_c21c3ac0an
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The available statistical paths for this dimension. Select one record and use Path and Role as a group. Do not concatenate them manually or mix roles from different paths.
	Paths []*GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths `json:"Paths,omitempty" xml:"Paths,omitempty" type:"Repeated"`
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsDimensions) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsDimensions) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) GetName() *string {
	return s.Name
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) GetPaths() []*GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths {
	return s.Paths
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) SetDisplayName(v string) *GetDerivedIndexOptionsResponseBodyDataParentsDimensions {
	s.DisplayName = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) SetModelId(v int64) *GetDerivedIndexOptionsResponseBodyDataParentsDimensions {
	s.ModelId = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) SetName(v string) *GetDerivedIndexOptionsResponseBodyDataParentsDimensions {
	s.Name = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) SetPaths(v []*GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) *GetDerivedIndexOptionsResponseBodyDataParentsDimensions {
	s.Paths = v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensions) Validate() error {
	if s.Paths != nil {
		for _, item := range s.Paths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths struct {
	// The original value of the statistical path. Pass this value as is to the Path parameter of the corresponding source and dimension.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The English name of the dimension role. If the selected path has a role, pass this value as is to the Role parameter.
	//
	// example:
	//
	// dim_c21c3ac0an
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// The Chinese name of the dimension role. This value is for display purposes only and cannot be used as the Role parameter.
	//
	// example:
	//
	// Associated common dimension
	RoleDisplayName *string `json:"RoleDisplayName,omitempty" xml:"RoleDisplayName,omitempty"`
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) GetPath() *string {
	return s.Path
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) GetRole() *string {
	return s.Role
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) GetRoleDisplayName() *string {
	return s.RoleDisplayName
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) SetPath(v string) *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths {
	s.Path = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) SetRole(v string) *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths {
	s.Role = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) SetRoleDisplayName(v string) *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths {
	s.RoleDisplayName = &v
	return s
}

func (s *GetDerivedIndexOptionsResponseBodyDataParentsDimensionsPaths) Validate() error {
	return dara.Validate(s)
}
