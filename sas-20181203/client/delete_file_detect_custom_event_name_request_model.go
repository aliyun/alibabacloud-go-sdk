// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFileDetectCustomEventNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIdList(v []*int64) *DeleteFileDetectCustomEventNameRequest
	GetIdList() []*int64
}

type DeleteFileDetectCustomEventNameRequest struct {
	// The list of threat label IDs.
	//
	// This parameter is required.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
}

func (s DeleteFileDetectCustomEventNameRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteFileDetectCustomEventNameRequest) GoString() string {
	return s.String()
}

func (s *DeleteFileDetectCustomEventNameRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *DeleteFileDetectCustomEventNameRequest) SetIdList(v []*int64) *DeleteFileDetectCustomEventNameRequest {
	s.IdList = v
	return s
}

func (s *DeleteFileDetectCustomEventNameRequest) Validate() error {
	return dara.Validate(s)
}
