// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePolarFsObjectsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DeletePolarFsObjectsShrinkRequest
	GetDBClusterId() *string
	SetObjectsToDeleteShrink(v string) *DeletePolarFsObjectsShrinkRequest
	GetObjectsToDeleteShrink() *string
	SetPolarFsInstanceId(v string) *DeletePolarFsObjectsShrinkRequest
	GetPolarFsInstanceId() *string
}

type DeletePolarFsObjectsShrinkRequest struct {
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
	ObjectsToDeleteShrink *string `json:"ObjectsToDelete,omitempty" xml:"ObjectsToDelete,omitempty"`
	// The PolarLakebase instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pfs-2ze0i7*****
	PolarFsInstanceId *string `json:"PolarFsInstanceId,omitempty" xml:"PolarFsInstanceId,omitempty"`
}

func (s DeletePolarFsObjectsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeletePolarFsObjectsShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeletePolarFsObjectsShrinkRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DeletePolarFsObjectsShrinkRequest) GetObjectsToDeleteShrink() *string {
	return s.ObjectsToDeleteShrink
}

func (s *DeletePolarFsObjectsShrinkRequest) GetPolarFsInstanceId() *string {
	return s.PolarFsInstanceId
}

func (s *DeletePolarFsObjectsShrinkRequest) SetDBClusterId(v string) *DeletePolarFsObjectsShrinkRequest {
	s.DBClusterId = &v
	return s
}

func (s *DeletePolarFsObjectsShrinkRequest) SetObjectsToDeleteShrink(v string) *DeletePolarFsObjectsShrinkRequest {
	s.ObjectsToDeleteShrink = &v
	return s
}

func (s *DeletePolarFsObjectsShrinkRequest) SetPolarFsInstanceId(v string) *DeletePolarFsObjectsShrinkRequest {
	s.PolarFsInstanceId = &v
	return s
}

func (s *DeletePolarFsObjectsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
