// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairStatisticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSitePairStatisticsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeSitePairStatisticsResponseBody
	GetMessage() *string
	SetPrimarySiteGatewayInfo(v *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) *DescribeSitePairStatisticsResponseBody
	GetPrimarySiteGatewayInfo() *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo
	SetPrimarySiteServers(v *DescribeSitePairStatisticsResponseBodyPrimarySiteServers) *DescribeSitePairStatisticsResponseBody
	GetPrimarySiteServers() *DescribeSitePairStatisticsResponseBodyPrimarySiteServers
	SetRequestId(v string) *DescribeSitePairStatisticsResponseBody
	GetRequestId() *string
	SetSecondarySiteGatewayInfo(v *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) *DescribeSitePairStatisticsResponseBody
	GetSecondarySiteGatewayInfo() *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo
	SetSecondarySiteServers(v *DescribeSitePairStatisticsResponseBodySecondarySiteServers) *DescribeSitePairStatisticsResponseBody
	GetSecondarySiteServers() *DescribeSitePairStatisticsResponseBodySecondarySiteServers
	SetSuccess(v bool) *DescribeSitePairStatisticsResponseBody
	GetSuccess() *bool
}

type DescribeSitePairStatisticsResponseBody struct {
	// Status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Response message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Information about the primary site gateway.
	PrimarySiteGatewayInfo *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo `json:"PrimarySiteGatewayInfo,omitempty" xml:"PrimarySiteGatewayInfo,omitempty" type:"Struct"`
	PrimarySiteServers     *DescribeSitePairStatisticsResponseBodyPrimarySiteServers     `json:"PrimarySiteServers,omitempty" xml:"PrimarySiteServers,omitempty" type:"Struct"`
	// Request ID.
	//
	// example:
	//
	// C0D9AAEE-8A21-5693-BCBD-8548914E4F3B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Information about the secondary site gateway.
	SecondarySiteGatewayInfo *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo `json:"SecondarySiteGatewayInfo,omitempty" xml:"SecondarySiteGatewayInfo,omitempty" type:"Struct"`
	SecondarySiteServers     *DescribeSitePairStatisticsResponseBodySecondarySiteServers     `json:"SecondarySiteServers,omitempty" xml:"SecondarySiteServers,omitempty" type:"Struct"`
	// Indicates whether the request succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeSitePairStatisticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSitePairStatisticsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSitePairStatisticsResponseBody) GetPrimarySiteGatewayInfo() *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo {
	return s.PrimarySiteGatewayInfo
}

func (s *DescribeSitePairStatisticsResponseBody) GetPrimarySiteServers() *DescribeSitePairStatisticsResponseBodyPrimarySiteServers {
	return s.PrimarySiteServers
}

func (s *DescribeSitePairStatisticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSitePairStatisticsResponseBody) GetSecondarySiteGatewayInfo() *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo {
	return s.SecondarySiteGatewayInfo
}

func (s *DescribeSitePairStatisticsResponseBody) GetSecondarySiteServers() *DescribeSitePairStatisticsResponseBodySecondarySiteServers {
	return s.SecondarySiteServers
}

func (s *DescribeSitePairStatisticsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSitePairStatisticsResponseBody) SetCode(v string) *DescribeSitePairStatisticsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetMessage(v string) *DescribeSitePairStatisticsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetPrimarySiteGatewayInfo(v *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) *DescribeSitePairStatisticsResponseBody {
	s.PrimarySiteGatewayInfo = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetPrimarySiteServers(v *DescribeSitePairStatisticsResponseBodyPrimarySiteServers) *DescribeSitePairStatisticsResponseBody {
	s.PrimarySiteServers = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetRequestId(v string) *DescribeSitePairStatisticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetSecondarySiteGatewayInfo(v *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) *DescribeSitePairStatisticsResponseBody {
	s.SecondarySiteGatewayInfo = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetSecondarySiteServers(v *DescribeSitePairStatisticsResponseBodySecondarySiteServers) *DescribeSitePairStatisticsResponseBody {
	s.SecondarySiteServers = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) SetSuccess(v bool) *DescribeSitePairStatisticsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBody) Validate() error {
	if s.PrimarySiteGatewayInfo != nil {
		if err := s.PrimarySiteGatewayInfo.Validate(); err != nil {
			return err
		}
	}
	if s.PrimarySiteServers != nil {
		if err := s.PrimarySiteServers.Validate(); err != nil {
			return err
		}
	}
	if s.SecondarySiteGatewayInfo != nil {
		if err := s.SecondarySiteGatewayInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SecondarySiteServers != nil {
		if err := s.SecondarySiteServers.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo struct {
	// Gateway ID.
	//
	// example:
	//
	// gw-000bzkmmlwgzptnzsdnh
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Timestamp of the last gateway heartbeat.
	//
	// example:
	//
	// 1642562996
	HeartbeatedTime *int64 `json:"HeartbeatedTime,omitempty" xml:"HeartbeatedTime,omitempty"`
	// Gateway status.
	//
	// example:
	//
	// connected
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Gateway version.
	//
	// example:
	//
	// 3.7.3
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) GetHeartbeatedTime() *int64 {
	return s.HeartbeatedTime
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) GetStatus() *string {
	return s.Status
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) GetVersion() *string {
	return s.Version
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) SetGatewayId(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo {
	s.GatewayId = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) SetHeartbeatedTime(v int64) *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo {
	s.HeartbeatedTime = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) SetStatus(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo {
	s.Status = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) SetVersion(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo {
	s.Version = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteGatewayInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeSitePairStatisticsResponseBodyPrimarySiteServers struct {
	Server []*DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer `json:"server,omitempty" xml:"server,omitempty" type:"Repeated"`
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteServers) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServers) GetServer() []*DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer {
	return s.Server
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServers) SetServer(v []*DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) *DescribeSitePairStatisticsResponseBodyPrimarySiteServers {
	s.Server = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServers) Validate() error {
	if s.Server != nil {
		for _, item := range s.Server {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer struct {
	AgentVersion     *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	IpAddress        *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	ServerId         *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) GetIpAddress() *string {
	return s.IpAddress
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) SetAgentVersion(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer {
	s.AgentVersion = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) SetConnectionStatus(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) SetIpAddress(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer {
	s.IpAddress = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) SetServerId(v string) *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer {
	s.ServerId = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodyPrimarySiteServersServer) Validate() error {
	return dara.Validate(s)
}

type DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo struct {
	// Gateway ID.
	//
	// example:
	//
	// gw-0005qxusucbigzug9wpe
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Timestamp of the last gateway heartbeat.
	//
	// example:
	//
	// 1642562996
	HeartbeatedTime *int64 `json:"HeartbeatedTime,omitempty" xml:"HeartbeatedTime,omitempty"`
	// Gateway status.
	//
	// example:
	//
	// connected
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Gateway version.
	//
	// example:
	//
	// 3.7.3
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) GetHeartbeatedTime() *int64 {
	return s.HeartbeatedTime
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) GetStatus() *string {
	return s.Status
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) GetVersion() *string {
	return s.Version
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) SetGatewayId(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo {
	s.GatewayId = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) SetHeartbeatedTime(v int64) *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo {
	s.HeartbeatedTime = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) SetStatus(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo {
	s.Status = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) SetVersion(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo {
	s.Version = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteGatewayInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeSitePairStatisticsResponseBodySecondarySiteServers struct {
	Server []*DescribeSitePairStatisticsResponseBodySecondarySiteServersServer `json:"server,omitempty" xml:"server,omitempty" type:"Repeated"`
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteServers) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServers) GetServer() []*DescribeSitePairStatisticsResponseBodySecondarySiteServersServer {
	return s.Server
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServers) SetServer(v []*DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) *DescribeSitePairStatisticsResponseBodySecondarySiteServers {
	s.Server = v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServers) Validate() error {
	if s.Server != nil {
		for _, item := range s.Server {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSitePairStatisticsResponseBodySecondarySiteServersServer struct {
	AgentVersion     *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	IpAddress        *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	ServerId         *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) GetIpAddress() *string {
	return s.IpAddress
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) SetAgentVersion(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer {
	s.AgentVersion = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) SetConnectionStatus(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) SetIpAddress(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer {
	s.IpAddress = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) SetServerId(v string) *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer {
	s.ServerId = &v
	return s
}

func (s *DescribeSitePairStatisticsResponseBodySecondarySiteServersServer) Validate() error {
	return dara.Validate(s)
}
