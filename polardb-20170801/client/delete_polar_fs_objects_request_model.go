// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePolarFsObjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DeletePolarFsObjectsRequest
	GetDBClusterId() *string
	SetObjectsToDelete(v []*string) *DeletePolarFsObjectsRequest
	GetObjectsToDelete() []*string
	SetPolarFsInstanceId(v string) *DeletePolarFsObjectsRequest
	GetPolarFsInstanceId() *string
}

type DeletePolarFsObjectsRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// pc-***
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The list of files to be deleted. Parameter value examples:
	//
	// - **Cold Storage Edition*	- Example directory path to be deleted: test001/
	//
	// - **Cold Storage Edition*	- Example file path to be deleted: test001/file.txt
	//
	// - **Basic Edition*	- Example directory path to be deleted: /dir
	//
	// - **Basic Edition*	- Example file path to be deleted: /dir/file.txt
	//
	// This parameter is required.
	ObjectsToDelete []*string `json:"ObjectsToDelete,omitempty" xml:"ObjectsToDelete,omitempty" type:"Repeated"`
	// The PolarLakebase instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pfs-2ze0i7*****
	PolarFsInstanceId *string `json:"PolarFsInstanceId,omitempty" xml:"PolarFsInstanceId,omitempty"`
}

func (s DeletePolarFsObjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s DeletePolarFsObjectsRequest) GoString() string {
	return s.String()
}

func (s *DeletePolarFsObjectsRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DeletePolarFsObjectsRequest) GetObjectsToDelete() []*string {
	return s.ObjectsToDelete
}

func (s *DeletePolarFsObjectsRequest) GetPolarFsInstanceId() *string {
	return s.PolarFsInstanceId
}

func (s *DeletePolarFsObjectsRequest) SetDBClusterId(v string) *DeletePolarFsObjectsRequest {
	s.DBClusterId = &v
	return s
}

func (s *DeletePolarFsObjectsRequest) SetObjectsToDelete(v []*string) *DeletePolarFsObjectsRequest {
	s.ObjectsToDelete = v
	return s
}

func (s *DeletePolarFsObjectsRequest) SetPolarFsInstanceId(v string) *DeletePolarFsObjectsRequest {
	s.PolarFsInstanceId = &v
	return s
}

func (s *DeletePolarFsObjectsRequest) Validate() error {
	return dara.Validate(s)
}
