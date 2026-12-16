// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitRepositoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListGitRepositoriesResponseBodyPagingInfo) *ListGitRepositoriesResponseBody
	GetPagingInfo() *ListGitRepositoriesResponseBodyPagingInfo
	SetRequestId(v string) *ListGitRepositoriesResponseBody
	GetRequestId() *string
}

type ListGitRepositoriesResponseBody struct {
	// The pagination information.
	//
	// example:
	//
	// example
	PagingInfo *ListGitRepositoriesResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGitRepositoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGitRepositoriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListGitRepositoriesResponseBody) GetPagingInfo() *ListGitRepositoriesResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListGitRepositoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGitRepositoriesResponseBody) SetPagingInfo(v *ListGitRepositoriesResponseBodyPagingInfo) *ListGitRepositoriesResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListGitRepositoriesResponseBody) SetRequestId(v string) *ListGitRepositoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGitRepositoriesResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGitRepositoriesResponseBodyPagingInfo struct {
	// The list of resources on the current page.
	//
	// example:
	//
	// example
	GitRepositories []*ListGitRepositoriesResponseBodyPagingInfoGitRepositories `json:"GitRepositories,omitempty" xml:"GitRepositories,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListGitRepositoriesResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListGitRepositoriesResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) GetGitRepositories() []*ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	return s.GitRepositories
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) SetGitRepositories(v []*ListGitRepositoriesResponseBodyPagingInfoGitRepositories) *ListGitRepositoriesResponseBodyPagingInfo {
	s.GitRepositories = v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) SetPageNumber(v int32) *ListGitRepositoriesResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) SetPageSize(v int32) *ListGitRepositoriesResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) SetTotalCount(v int32) *ListGitRepositoriesResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfo) Validate() error {
	if s.GitRepositories != nil {
		for _, item := range s.GitRepositories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitRepositoriesResponseBodyPagingInfoGitRepositories struct {
	// The code synchronization status.
	//
	// example:
	//
	// example
	CodeSyncStatus *string `json:"CodeSyncStatus,omitempty" xml:"CodeSyncStatus,omitempty"`
	// The connection configuration in JSON format. The private key is always masked as ******.
	//
	// example:
	//
	// example
	ConnectionProperties *string `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The connection and authentication mode.
	//
	// example:
	//
	// example
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The creation time. Unit: milliseconds.
	//
	// example:
	//
	// 1
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator.
	//
	// example:
	//
	// example
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The ID of the code repository configuration.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The branches managed by the system.
	//
	// example:
	//
	// example
	ManagedBranches []*ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches `json:"ManagedBranches,omitempty" xml:"ManagedBranches,omitempty" type:"Repeated"`
	// The reason why synchronization failed to start.
	//
	// example:
	//
	// example
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The modifier.
	//
	// example:
	//
	// example
	Modifier *string `json:"Modifier,omitempty" xml:"Modifier,omitempty"`
	// The modification time. Unit: milliseconds.
	//
	// example:
	//
	// 1
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 1
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListGitRepositoriesResponseBodyPagingInfoGitRepositories) String() string {
	return dara.Prettify(s)
}

func (s ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GoString() string {
	return s.String()
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetCodeSyncStatus() *string {
	return s.CodeSyncStatus
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetCreator() *string {
	return s.Creator
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetId() *string {
	return s.Id
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetManagedBranches() []*ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches {
	return s.ManagedBranches
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetMessage() *string {
	return s.Message
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetModifier() *string {
	return s.Modifier
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetCodeSyncStatus(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.CodeSyncStatus = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetConnectionProperties(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.ConnectionProperties = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetConnectionPropertiesMode(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetCreateTime(v int64) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.CreateTime = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetCreator(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.Creator = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetId(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.Id = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetManagedBranches(v []*ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.ManagedBranches = v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetMessage(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.Message = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetModifier(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.Modifier = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetModifyTime(v int64) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.ModifyTime = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) SetProjectId(v int64) *ListGitRepositoriesResponseBodyPagingInfoGitRepositories {
	s.ProjectId = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositories) Validate() error {
	if s.ManagedBranches != nil {
		for _, item := range s.ManagedBranches {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches struct {
	// The name of the system branch.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The role of the branch. Only SystemSave is supported in this batch.
	//
	// example:
	//
	// example
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) String() string {
	return dara.Prettify(s)
}

func (s ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) GoString() string {
	return s.String()
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) GetName() *string {
	return s.Name
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) GetType() *string {
	return s.Type
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) SetName(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches {
	s.Name = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) SetType(v string) *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches {
	s.Type = &v
	return s
}

func (s *ListGitRepositoriesResponseBodyPagingInfoGitRepositoriesManagedBranches) Validate() error {
	return dara.Validate(s)
}
