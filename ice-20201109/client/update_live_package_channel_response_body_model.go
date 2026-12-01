// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLivePackageChannelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetLivePackageChannel(v *UpdateLivePackageChannelResponseBodyLivePackageChannel) *UpdateLivePackageChannelResponseBody
	GetLivePackageChannel() *UpdateLivePackageChannelResponseBodyLivePackageChannel
	SetRequestId(v string) *UpdateLivePackageChannelResponseBody
	GetRequestId() *string
}

type UpdateLivePackageChannelResponseBody struct {
	// The detailed information about the live packaging channel.
	LivePackageChannel *UpdateLivePackageChannelResponseBodyLivePackageChannel `json:"LivePackageChannel,omitempty" xml:"LivePackageChannel,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 771A1414-27BF-53E6-AB73-EFCB*****ACF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateLivePackageChannelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivePackageChannelResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateLivePackageChannelResponseBody) GetLivePackageChannel() *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	return s.LivePackageChannel
}

func (s *UpdateLivePackageChannelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateLivePackageChannelResponseBody) SetLivePackageChannel(v *UpdateLivePackageChannelResponseBodyLivePackageChannel) *UpdateLivePackageChannelResponseBody {
	s.LivePackageChannel = v
	return s
}

func (s *UpdateLivePackageChannelResponseBody) SetRequestId(v string) *UpdateLivePackageChannelResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBody) Validate() error {
	if s.LivePackageChannel != nil {
		if err := s.LivePackageChannel.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateLivePackageChannelResponseBodyLivePackageChannel struct {
	// The name of the channel.
	//
	// example:
	//
	// channel-1
	ChannelName *string `json:"ChannelName,omitempty" xml:"ChannelName,omitempty"`
	// The time when the channel was created. The time follows the ISO 8601 standard in UTC (ending with Z).
	//
	// example:
	//
	// 2024-07-16T02:24:42Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the channel. The description can be up to 1,000 characters in length.
	//
	// example:
	//
	// This is a test channel
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the channel group.
	//
	// example:
	//
	// channel-group-1
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The array of ingest endpoints.
	IngestEndpoints []*UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints `json:"IngestEndpoints,omitempty" xml:"IngestEndpoints,omitempty" type:"Repeated"`
	// The time when the channel was last modified.
	//
	// example:
	//
	// 2024-07-16T02:24:42Z
	LastModified *string `json:"LastModified,omitempty" xml:"LastModified,omitempty"`
	// The input stream protocol. Valid values: HLS, HLS_CMAF, and SRT_RTMP.
	//
	// example:
	//
	// HLS
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The number of segments in the input stream.
	//
	// example:
	//
	// 3
	SegmentCount *int32 `json:"SegmentCount,omitempty" xml:"SegmentCount,omitempty"`
	// The duration of each segment in the input stream.
	//
	// example:
	//
	// 5
	SegmentDuration *int32 `json:"SegmentDuration,omitempty" xml:"SegmentDuration,omitempty"`
}

func (s UpdateLivePackageChannelResponseBodyLivePackageChannel) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivePackageChannelResponseBodyLivePackageChannel) GoString() string {
	return s.String()
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetChannelName() *string {
	return s.ChannelName
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetCreateTime() *string {
	return s.CreateTime
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetDescription() *string {
	return s.Description
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetGroupName() *string {
	return s.GroupName
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetIngestEndpoints() []*UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints {
	return s.IngestEndpoints
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetLastModified() *string {
	return s.LastModified
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetSegmentCount() *int32 {
	return s.SegmentCount
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) GetSegmentDuration() *int32 {
	return s.SegmentDuration
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetChannelName(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.ChannelName = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetCreateTime(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.CreateTime = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetDescription(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.Description = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetGroupName(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.GroupName = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetIngestEndpoints(v []*UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.IngestEndpoints = v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetLastModified(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.LastModified = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetProtocol(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.Protocol = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetSegmentCount(v int32) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.SegmentCount = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) SetSegmentDuration(v int32) *UpdateLivePackageChannelResponseBodyLivePackageChannel {
	s.SegmentDuration = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannel) Validate() error {
	if s.IngestEndpoints != nil {
		for _, item := range s.IngestEndpoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints struct {
	// The ID of the ingest endpoint.
	//
	// example:
	//
	// ingest1
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The password.
	//
	// example:
	//
	// 2F9e******b569c8
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The URL of the ingest endpoint.
	//
	// example:
	//
	// http://xxx-1.packagepush-abcxxx.ap-southeast-1.aliyuncsiceintl.com/v1/group01/1/ch01/manifest
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// The username.
	//
	// example:
	//
	// us12******das
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) GoString() string {
	return s.String()
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) GetId() *string {
	return s.Id
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) GetPassword() *string {
	return s.Password
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) GetUrl() *string {
	return s.Url
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) GetUsername() *string {
	return s.Username
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) SetId(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints {
	s.Id = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) SetPassword(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints {
	s.Password = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) SetUrl(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints {
	s.Url = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) SetUsername(v string) *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints {
	s.Username = &v
	return s
}

func (s *UpdateLivePackageChannelResponseBodyLivePackageChannelIngestEndpoints) Validate() error {
	return dara.Validate(s)
}
