// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUnknownThreatDetectProcessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProcessIdList(v []*string) *DeleteUnknownThreatDetectProcessRequest
	GetProcessIdList() []*string
	SetResourceDirectoryAccountId(v int64) *DeleteUnknownThreatDetectProcessRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteUnknownThreatDetectProcessRequest struct {
	// The list of process IDs. This parameter is required. If it is not provided, the service returns InvalidId (HTTP 400) with the error message: Id must not be null idList must not be null!
	ProcessIdList              []*string `json:"ProcessIdList,omitempty" xml:"ProcessIdList,omitempty" type:"Repeated"`
	ResourceDirectoryAccountId *int64    `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteUnknownThreatDetectProcessRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUnknownThreatDetectProcessRequest) GoString() string {
	return s.String()
}

func (s *DeleteUnknownThreatDetectProcessRequest) GetProcessIdList() []*string {
	return s.ProcessIdList
}

func (s *DeleteUnknownThreatDetectProcessRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteUnknownThreatDetectProcessRequest) SetProcessIdList(v []*string) *DeleteUnknownThreatDetectProcessRequest {
	s.ProcessIdList = v
	return s
}

func (s *DeleteUnknownThreatDetectProcessRequest) SetResourceDirectoryAccountId(v int64) *DeleteUnknownThreatDetectProcessRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteUnknownThreatDetectProcessRequest) Validate() error {
	return dara.Validate(s)
}
