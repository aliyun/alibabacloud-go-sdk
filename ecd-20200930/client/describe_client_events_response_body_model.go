// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClientEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvents(v []*DescribeClientEventsResponseBodyEvents) *DescribeClientEventsResponseBody
	GetEvents() []*DescribeClientEventsResponseBodyEvents
	SetNextToken(v string) *DescribeClientEventsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *DescribeClientEventsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeClientEventsResponseBody
	GetTotalCount() *int32
}

type DescribeClientEventsResponseBody struct {
	// The user events.
	Events []*DescribeClientEventsResponseBodyEvents `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The token used to start the next query. An empty NextToken indicates that no more results are available.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6nmB7qrRFJ8vmttjxPL****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 28A40F12-F340-442B-A35F-46EF6A03227B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total count.
	//
	// example:
	//
	// 15
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeClientEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeClientEventsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeClientEventsResponseBody) GetEvents() []*DescribeClientEventsResponseBodyEvents {
	return s.Events
}

func (s *DescribeClientEventsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeClientEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeClientEventsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeClientEventsResponseBody) SetEvents(v []*DescribeClientEventsResponseBodyEvents) *DescribeClientEventsResponseBody {
	s.Events = v
	return s
}

func (s *DescribeClientEventsResponseBody) SetNextToken(v string) *DescribeClientEventsResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeClientEventsResponseBody) SetRequestId(v string) *DescribeClientEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeClientEventsResponseBody) SetTotalCount(v int32) *DescribeClientEventsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeClientEventsResponseBody) Validate() error {
	if s.Events != nil {
		for _, item := range s.Events {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeClientEventsResponseBodyEvents struct {
	// The information about the Alibaba Cloud account associated with the event.
	//
	// example:
	//
	// 112259558861****
	AliUid *string `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The number of received bytes. Unit: bytes.
	//
	// example:
	//
	// 8665
	BytesReceived *string `json:"BytesReceived,omitempty" xml:"BytesReceived,omitempty"`
	// The number of sent bytes. Unit: bytes.
	//
	// example:
	//
	// 2345
	BytesSend *string `json:"BytesSend,omitempty" xml:"BytesSend,omitempty"`
	// The Chinese name of the city to which the client IP address belongs.
	//
	// example:
	//
	// 北京市
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// The English name of the city to which the client IP address belongs.
	//
	// example:
	//
	// Beijing
	CityEn *string `json:"CityEn,omitempty" xml:"CityEn,omitempty"`
	// The client IP address.
	//
	// example:
	//
	// 100.68.*.*
	ClientIp *string `json:"ClientIp,omitempty" xml:"ClientIp,omitempty"`
	// The client operating system.
	//
	// example:
	//
	// Darwin 17.7.0 x64
	ClientOS *string `json:"ClientOS,omitempty" xml:"ClientOS,omitempty"`
	// The client version.
	//
	// example:
	//
	// 1.0.4 202012021700
	ClientVersion *string `json:"ClientVersion,omitempty" xml:"ClientVersion,omitempty"`
	// The description.
	//
	// example:
	//
	// User logon event
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the cloud desktop group.
	//
	// example:
	//
	// dg-kadkdfaf****
	DesktopGroupId *string `json:"DesktopGroupId,omitempty" xml:"DesktopGroupId,omitempty"`
	// The name of the cloud desktop group.
	//
	// example:
	//
	// testName
	DesktopGroupName *string `json:"DesktopGroupName,omitempty" xml:"DesktopGroupName,omitempty"`
	// The ID of the cloud desktop.
	//
	// example:
	//
	// ecd-8fupvkhg0aayu****
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The IP address of the cloud desktop.
	//
	// example:
	//
	// 10.10.XX.XX
	DesktopIp *string `json:"DesktopIp,omitempty" xml:"DesktopIp,omitempty"`
	// The name of the cloud desktop.
	//
	// example:
	//
	// Finance Department Cloud Desktop
	DesktopName *string `json:"DesktopName,omitempty" xml:"DesktopName,omitempty"`
	// The ID of the directory to which the cloud desktop belongs.
	//
	// example:
	//
	// cn-hangzhou+dir-bh77qa8nmjot4****
	DirectoryId *string `json:"DirectoryId,omitempty" xml:"DirectoryId,omitempty"`
	// The directory type.
	//
	// example:
	//
	// RAM
	DirectoryType *string `json:"DirectoryType,omitempty" xml:"DirectoryType,omitempty"`
	// The logon user information, which is the Resource Access Management (RAM) user ID or the Active Directory (AD) username.
	//
	// example:
	//
	// 28961708130834****
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The event ID.
	//
	// example:
	//
	// 5651188b-3070-d1cc-5311-75753d59****
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The time when the event occurred. The time is displayed in UTC and follows the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2020-11-30T06:32:31Z
	EventTime *string `json:"EventTime,omitempty" xml:"EventTime,omitempty"`
	// The event type.
	//
	// example:
	//
	// DESKTOP_DISCONNECT
	EventType *string `json:"EventType,omitempty" xml:"EventType,omitempty"`
	// The ID of the office network to which the cloud desktop belongs.
	//
	// example:
	//
	// cn-hangzhou+dir-bh77qa8nmjot4****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The name of the office network.
	//
	// example:
	//
	// R&D Department Office Network
	OfficeSiteName *string `json:"OfficeSiteName,omitempty" xml:"OfficeSiteName,omitempty"`
	// The account system type of the office network.
	//
	// example:
	//
	// SIMPLE
	OfficeSiteType *string `json:"OfficeSiteType,omitempty" xml:"OfficeSiteType,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The status of the event action. This field is generally included in `DESKTOP_DISCONNECT` and `GET_CONNECTION_TICKET` events. Valid values:
	//
	// - 200: Success.
	//
	// - A failure message, such as FailedToGetConnectionTicket.
	//
	// example:
	//
	// 200
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The terminal information.
	TerminalInfo *DescribeClientEventsResponseBodyEventsTerminalInfo `json:"TerminalInfo,omitempty" xml:"TerminalInfo,omitempty" type:"Struct"`
}

func (s DescribeClientEventsResponseBodyEvents) String() string {
	return dara.Prettify(s)
}

func (s DescribeClientEventsResponseBodyEvents) GoString() string {
	return s.String()
}

func (s *DescribeClientEventsResponseBodyEvents) GetAliUid() *string {
	return s.AliUid
}

func (s *DescribeClientEventsResponseBodyEvents) GetBytesReceived() *string {
	return s.BytesReceived
}

func (s *DescribeClientEventsResponseBodyEvents) GetBytesSend() *string {
	return s.BytesSend
}

func (s *DescribeClientEventsResponseBodyEvents) GetCity() *string {
	return s.City
}

func (s *DescribeClientEventsResponseBodyEvents) GetCityEn() *string {
	return s.CityEn
}

func (s *DescribeClientEventsResponseBodyEvents) GetClientIp() *string {
	return s.ClientIp
}

func (s *DescribeClientEventsResponseBodyEvents) GetClientOS() *string {
	return s.ClientOS
}

func (s *DescribeClientEventsResponseBodyEvents) GetClientVersion() *string {
	return s.ClientVersion
}

func (s *DescribeClientEventsResponseBodyEvents) GetDescription() *string {
	return s.Description
}

func (s *DescribeClientEventsResponseBodyEvents) GetDesktopGroupId() *string {
	return s.DesktopGroupId
}

func (s *DescribeClientEventsResponseBodyEvents) GetDesktopGroupName() *string {
	return s.DesktopGroupName
}

func (s *DescribeClientEventsResponseBodyEvents) GetDesktopId() *string {
	return s.DesktopId
}

func (s *DescribeClientEventsResponseBodyEvents) GetDesktopIp() *string {
	return s.DesktopIp
}

func (s *DescribeClientEventsResponseBodyEvents) GetDesktopName() *string {
	return s.DesktopName
}

func (s *DescribeClientEventsResponseBodyEvents) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *DescribeClientEventsResponseBodyEvents) GetDirectoryType() *string {
	return s.DirectoryType
}

func (s *DescribeClientEventsResponseBodyEvents) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeClientEventsResponseBodyEvents) GetEventId() *string {
	return s.EventId
}

func (s *DescribeClientEventsResponseBodyEvents) GetEventTime() *string {
	return s.EventTime
}

func (s *DescribeClientEventsResponseBodyEvents) GetEventType() *string {
	return s.EventType
}

func (s *DescribeClientEventsResponseBodyEvents) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *DescribeClientEventsResponseBodyEvents) GetOfficeSiteName() *string {
	return s.OfficeSiteName
}

func (s *DescribeClientEventsResponseBodyEvents) GetOfficeSiteType() *string {
	return s.OfficeSiteType
}

func (s *DescribeClientEventsResponseBodyEvents) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeClientEventsResponseBodyEvents) GetStatus() *string {
	return s.Status
}

func (s *DescribeClientEventsResponseBodyEvents) GetTerminalInfo() *DescribeClientEventsResponseBodyEventsTerminalInfo {
	return s.TerminalInfo
}

func (s *DescribeClientEventsResponseBodyEvents) SetAliUid(v string) *DescribeClientEventsResponseBodyEvents {
	s.AliUid = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetBytesReceived(v string) *DescribeClientEventsResponseBodyEvents {
	s.BytesReceived = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetBytesSend(v string) *DescribeClientEventsResponseBodyEvents {
	s.BytesSend = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetCity(v string) *DescribeClientEventsResponseBodyEvents {
	s.City = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetCityEn(v string) *DescribeClientEventsResponseBodyEvents {
	s.CityEn = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetClientIp(v string) *DescribeClientEventsResponseBodyEvents {
	s.ClientIp = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetClientOS(v string) *DescribeClientEventsResponseBodyEvents {
	s.ClientOS = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetClientVersion(v string) *DescribeClientEventsResponseBodyEvents {
	s.ClientVersion = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDescription(v string) *DescribeClientEventsResponseBodyEvents {
	s.Description = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDesktopGroupId(v string) *DescribeClientEventsResponseBodyEvents {
	s.DesktopGroupId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDesktopGroupName(v string) *DescribeClientEventsResponseBodyEvents {
	s.DesktopGroupName = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDesktopId(v string) *DescribeClientEventsResponseBodyEvents {
	s.DesktopId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDesktopIp(v string) *DescribeClientEventsResponseBodyEvents {
	s.DesktopIp = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDesktopName(v string) *DescribeClientEventsResponseBodyEvents {
	s.DesktopName = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDirectoryId(v string) *DescribeClientEventsResponseBodyEvents {
	s.DirectoryId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetDirectoryType(v string) *DescribeClientEventsResponseBodyEvents {
	s.DirectoryType = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetEndUserId(v string) *DescribeClientEventsResponseBodyEvents {
	s.EndUserId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetEventId(v string) *DescribeClientEventsResponseBodyEvents {
	s.EventId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetEventTime(v string) *DescribeClientEventsResponseBodyEvents {
	s.EventTime = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetEventType(v string) *DescribeClientEventsResponseBodyEvents {
	s.EventType = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetOfficeSiteId(v string) *DescribeClientEventsResponseBodyEvents {
	s.OfficeSiteId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetOfficeSiteName(v string) *DescribeClientEventsResponseBodyEvents {
	s.OfficeSiteName = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetOfficeSiteType(v string) *DescribeClientEventsResponseBodyEvents {
	s.OfficeSiteType = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetRegionId(v string) *DescribeClientEventsResponseBodyEvents {
	s.RegionId = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetStatus(v string) *DescribeClientEventsResponseBodyEvents {
	s.Status = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) SetTerminalInfo(v *DescribeClientEventsResponseBodyEventsTerminalInfo) *DescribeClientEventsResponseBodyEvents {
	s.TerminalInfo = v
	return s
}

func (s *DescribeClientEventsResponseBodyEvents) Validate() error {
	if s.TerminalInfo != nil {
		if err := s.TerminalInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeClientEventsResponseBodyEventsTerminalInfo struct {
	// The terminal device type.
	//
	// example:
	//
	// wuying_mac_x86_64
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The terminal type.
	//
	// example:
	//
	// Mac
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// The terminal serial number.
	//
	// example:
	//
	// 96c530bc-6095-4014-8bbc-d461b8ac****
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
}

func (s DescribeClientEventsResponseBodyEventsTerminalInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeClientEventsResponseBodyEventsTerminalInfo) GoString() string {
	return s.String()
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) GetModel() *string {
	return s.Model
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) GetProductName() *string {
	return s.ProductName
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) SetModel(v string) *DescribeClientEventsResponseBodyEventsTerminalInfo {
	s.Model = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) SetProductName(v string) *DescribeClientEventsResponseBodyEventsTerminalInfo {
	s.ProductName = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) SetSerialNumber(v string) *DescribeClientEventsResponseBodyEventsTerminalInfo {
	s.SerialNumber = &v
	return s
}

func (s *DescribeClientEventsResponseBodyEventsTerminalInfo) Validate() error {
	return dara.Validate(s)
}
