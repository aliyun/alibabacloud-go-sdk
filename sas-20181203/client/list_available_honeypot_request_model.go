// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableHoneypotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNodeId(v string) *ListAvailableHoneypotRequest
	GetNodeId() *string
	SetResourceDirectoryAccountId(v int64) *ListAvailableHoneypotRequest
	GetResourceDirectoryAccountId() *int64
}

type ListAvailableHoneypotRequest struct {
	// The ID of the honeypot management node.
	//
	// example:
	//
	// 4341018b-8e01-43f6-b1d2-af29a2a4****
	NodeId                     *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListAvailableHoneypotRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableHoneypotRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableHoneypotRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *ListAvailableHoneypotRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAvailableHoneypotRequest) SetNodeId(v string) *ListAvailableHoneypotRequest {
	s.NodeId = &v
	return s
}

func (s *ListAvailableHoneypotRequest) SetResourceDirectoryAccountId(v int64) *ListAvailableHoneypotRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAvailableHoneypotRequest) Validate() error {
	return dara.Validate(s)
}
