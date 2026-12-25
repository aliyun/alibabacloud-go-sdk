// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleMaliciousFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileIdList(v []*int64) *HandleMaliciousFilesRequest
	GetFileIdList() []*int64
	SetOperation(v string) *HandleMaliciousFilesRequest
	GetOperation() *string
	SetResourceDirectoryAccountId(v int64) *HandleMaliciousFilesRequest
	GetResourceDirectoryAccountId() *int64
}

type HandleMaliciousFilesRequest struct {
	// The list of IDs of the files to be processed.
	//
	// > You can call the [ListAgentlessMaliciousFiles](~~ListAgentlessMaliciousFiles~~) operation to obtain the IDs.
	//
	// > -
	FileIdList []*int64 `json:"FileIdList,omitempty" xml:"FileIdList,omitempty" type:"Repeated"`
	// The type of the operation. Valid values:
	//
	// - addWhitelist: Adds the alerts to the whitelist.
	//
	// - offWhitelist: Removes the alerts from the whitelist.
	//
	// example:
	//
	// addWhitelist
	Operation                  *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s HandleMaliciousFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s HandleMaliciousFilesRequest) GoString() string {
	return s.String()
}

func (s *HandleMaliciousFilesRequest) GetFileIdList() []*int64 {
	return s.FileIdList
}

func (s *HandleMaliciousFilesRequest) GetOperation() *string {
	return s.Operation
}

func (s *HandleMaliciousFilesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *HandleMaliciousFilesRequest) SetFileIdList(v []*int64) *HandleMaliciousFilesRequest {
	s.FileIdList = v
	return s
}

func (s *HandleMaliciousFilesRequest) SetOperation(v string) *HandleMaliciousFilesRequest {
	s.Operation = &v
	return s
}

func (s *HandleMaliciousFilesRequest) SetResourceDirectoryAccountId(v int64) *HandleMaliciousFilesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *HandleMaliciousFilesRequest) Validate() error {
	return dara.Validate(s)
}
