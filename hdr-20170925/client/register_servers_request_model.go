// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterServersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPort(v int32) *RegisterServersRequest
	GetAgentPort() *int32
	SetServerInstancesInfo(v string) *RegisterServersRequest
	GetServerInstancesInfo() *string
	SetSitePairId(v string) *RegisterServersRequest
	GetSitePairId() *string
}

type RegisterServersRequest struct {
	// Agent service port. Default is 9080.
	//
	// example:
	//
	// 9080
	AgentPort *int32 `json:"AgentPort,omitempty" xml:"AgentPort,omitempty"`
	// Server registration information
	//
	// example:
	//
	// "[{\"instanceId\":\"i-uf60ngpe9sseu5gsgu45\",\"privateIpAddress\":\"192.168.1.198\",\"osType\":\"linux\",\"osName\":\"CentOS  7.8 64位\",\"cpu\":2,\"memory\":4294967296,\"hostName\":\"hdr-test\"}]"
	ServerInstancesInfo *string `json:"ServerInstancesInfo,omitempty" xml:"ServerInstancesInfo,omitempty"`
	// Site pair ID
	//
	// example:
	//
	// s-000cm9ax8sgzwujrzdwt
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s RegisterServersRequest) String() string {
	return dara.Prettify(s)
}

func (s RegisterServersRequest) GoString() string {
	return s.String()
}

func (s *RegisterServersRequest) GetAgentPort() *int32 {
	return s.AgentPort
}

func (s *RegisterServersRequest) GetServerInstancesInfo() *string {
	return s.ServerInstancesInfo
}

func (s *RegisterServersRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *RegisterServersRequest) SetAgentPort(v int32) *RegisterServersRequest {
	s.AgentPort = &v
	return s
}

func (s *RegisterServersRequest) SetServerInstancesInfo(v string) *RegisterServersRequest {
	s.ServerInstancesInfo = &v
	return s
}

func (s *RegisterServersRequest) SetSitePairId(v string) *RegisterServersRequest {
	s.SitePairId = &v
	return s
}

func (s *RegisterServersRequest) Validate() error {
	return dara.Validate(s)
}
