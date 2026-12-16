// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitRepositoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGitRepository(v *GetGitRepositoryResponseBodyGitRepository) *GetGitRepositoryResponseBody
	GetGitRepository() *GetGitRepositoryResponseBodyGitRepository
	SetRequestId(v string) *GetGitRepositoryResponseBody
	GetRequestId() *string
}

type GetGitRepositoryResponseBody struct {
	// The resource details.
	//
	// example:
	//
	// example
	GitRepository *GetGitRepositoryResponseBodyGitRepository `json:"GitRepository,omitempty" xml:"GitRepository,omitempty" type:"Struct"`
	// The request identifier.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetGitRepositoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryResponseBody) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryResponseBody) GetGitRepository() *GetGitRepositoryResponseBodyGitRepository {
	return s.GitRepository
}

func (s *GetGitRepositoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGitRepositoryResponseBody) SetGitRepository(v *GetGitRepositoryResponseBodyGitRepository) *GetGitRepositoryResponseBody {
	s.GitRepository = v
	return s
}

func (s *GetGitRepositoryResponseBody) SetRequestId(v string) *GetGitRepositoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGitRepositoryResponseBody) Validate() error {
	if s.GitRepository != nil {
		if err := s.GitRepository.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGitRepositoryResponseBodyGitRepository struct {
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
	// The creation time in milliseconds.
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
	// The code repository configuration identifier.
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
	ManagedBranches []*GetGitRepositoryResponseBodyGitRepositoryManagedBranches `json:"ManagedBranches,omitempty" xml:"ManagedBranches,omitempty" type:"Repeated"`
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
	// The modification time in milliseconds.
	//
	// example:
	//
	// 1
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The workspace identifier.
	//
	// example:
	//
	// 1
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetGitRepositoryResponseBodyGitRepository) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryResponseBodyGitRepository) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetCodeSyncStatus() *string {
	return s.CodeSyncStatus
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetCreator() *string {
	return s.Creator
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetId() *string {
	return s.Id
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetManagedBranches() []*GetGitRepositoryResponseBodyGitRepositoryManagedBranches {
	return s.ManagedBranches
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetMessage() *string {
	return s.Message
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetModifier() *string {
	return s.Modifier
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *GetGitRepositoryResponseBodyGitRepository) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetCodeSyncStatus(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.CodeSyncStatus = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetConnectionProperties(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.ConnectionProperties = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetConnectionPropertiesMode(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetCreateTime(v int64) *GetGitRepositoryResponseBodyGitRepository {
	s.CreateTime = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetCreator(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.Creator = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetId(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.Id = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetManagedBranches(v []*GetGitRepositoryResponseBodyGitRepositoryManagedBranches) *GetGitRepositoryResponseBodyGitRepository {
	s.ManagedBranches = v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetMessage(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.Message = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetModifier(v string) *GetGitRepositoryResponseBodyGitRepository {
	s.Modifier = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetModifyTime(v int64) *GetGitRepositoryResponseBodyGitRepository {
	s.ModifyTime = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) SetProjectId(v int64) *GetGitRepositoryResponseBodyGitRepository {
	s.ProjectId = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepository) Validate() error {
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

type GetGitRepositoryResponseBodyGitRepositoryManagedBranches struct {
	// The name of the system branch.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The branch role. Only SystemSave is supported in this batch.
	//
	// example:
	//
	// example
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetGitRepositoryResponseBodyGitRepositoryManagedBranches) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryResponseBodyGitRepositoryManagedBranches) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryResponseBodyGitRepositoryManagedBranches) GetName() *string {
	return s.Name
}

func (s *GetGitRepositoryResponseBodyGitRepositoryManagedBranches) GetType() *string {
	return s.Type
}

func (s *GetGitRepositoryResponseBodyGitRepositoryManagedBranches) SetName(v string) *GetGitRepositoryResponseBodyGitRepositoryManagedBranches {
	s.Name = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepositoryManagedBranches) SetType(v string) *GetGitRepositoryResponseBodyGitRepositoryManagedBranches {
	s.Type = &v
	return s
}

func (s *GetGitRepositoryResponseBodyGitRepositoryManagedBranches) Validate() error {
	return dara.Validate(s)
}
