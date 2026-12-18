// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLifecycleRetrieveJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemId(v string) *DeleteLifecycleRetrieveJobRequest
	GetFileSystemId() *string
	SetJobId(v string) *DeleteLifecycleRetrieveJobRequest
	GetJobId() *string
}

type DeleteLifecycleRetrieveJobRequest struct {
	// The ID of the file system.
	//
	// example:
	//
	// bmcpfs-02001ux5qhk6x****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The ID of the data retrieval task.
	//
	// This parameter is required.
	//
	// example:
	//
	// lrj-nfstest-ia-160****853-hshvw
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s DeleteLifecycleRetrieveJobRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLifecycleRetrieveJobRequest) GoString() string {
	return s.String()
}

func (s *DeleteLifecycleRetrieveJobRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DeleteLifecycleRetrieveJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *DeleteLifecycleRetrieveJobRequest) SetFileSystemId(v string) *DeleteLifecycleRetrieveJobRequest {
	s.FileSystemId = &v
	return s
}

func (s *DeleteLifecycleRetrieveJobRequest) SetJobId(v string) *DeleteLifecycleRetrieveJobRequest {
	s.JobId = &v
	return s
}

func (s *DeleteLifecycleRetrieveJobRequest) Validate() error {
	return dara.Validate(s)
}
