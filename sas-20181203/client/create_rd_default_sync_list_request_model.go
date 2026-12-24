// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRdDefaultSyncListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFolderIds(v string) *CreateRdDefaultSyncListRequest
	GetFolderIds() *string
	SetResourceDirectoryAccountId(v int64) *CreateRdDefaultSyncListRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateRdDefaultSyncListRequest struct {
	// The IDs of the folders in the resource directory.
	//
	// > You can call the [GetRdTree](~~GetRdTree~~) operation to obtain the folder IDs. Separate multiple folder IDs with commas (,). If you do not specify this parameter, the existing configuration list is cleared.
	//
	// example:
	//
	// fd-BwoXuf****,fd-CFamY7****
	FolderIds                  *string `json:"FolderIds,omitempty" xml:"FolderIds,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateRdDefaultSyncListRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRdDefaultSyncListRequest) GoString() string {
	return s.String()
}

func (s *CreateRdDefaultSyncListRequest) GetFolderIds() *string {
	return s.FolderIds
}

func (s *CreateRdDefaultSyncListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateRdDefaultSyncListRequest) SetFolderIds(v string) *CreateRdDefaultSyncListRequest {
	s.FolderIds = &v
	return s
}

func (s *CreateRdDefaultSyncListRequest) SetResourceDirectoryAccountId(v int64) *CreateRdDefaultSyncListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateRdDefaultSyncListRequest) Validate() error {
	return dara.Validate(s)
}
