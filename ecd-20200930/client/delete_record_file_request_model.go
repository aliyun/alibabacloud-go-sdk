// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecordFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileNames(v []*string) *DeleteRecordFileRequest
	GetFileNames() []*string
	SetRegionId(v string) *DeleteRecordFileRequest
	GetRegionId() *string
}

type DeleteRecordFileRequest struct {
	// The list of screen recording file names to delete.
	//
	// This parameter is required.
	FileNames []*string `json:"FileNames,omitempty" xml:"FileNames,omitempty" type:"Repeated"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteRecordFileRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecordFileRequest) GoString() string {
	return s.String()
}

func (s *DeleteRecordFileRequest) GetFileNames() []*string {
	return s.FileNames
}

func (s *DeleteRecordFileRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteRecordFileRequest) SetFileNames(v []*string) *DeleteRecordFileRequest {
	s.FileNames = v
	return s
}

func (s *DeleteRecordFileRequest) SetRegionId(v string) *DeleteRecordFileRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteRecordFileRequest) Validate() error {
	return dara.Validate(s)
}
