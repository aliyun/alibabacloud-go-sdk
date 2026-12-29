// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetMediasResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIgnoredList(v []*string) *BatchGetMediasResponseBody
	GetIgnoredList() []*string
	SetMediaInfos(v []*BatchGetMediasResponseBodyMediaInfos) *BatchGetMediasResponseBody
	GetMediaInfos() []*BatchGetMediasResponseBodyMediaInfos
	SetRequestId(v string) *BatchGetMediasResponseBody
	GetRequestId() *string
}

type BatchGetMediasResponseBody struct {
	// The IDs that failed to be retrieved.
	IgnoredList []*string `json:"IgnoredList,omitempty" xml:"IgnoredList,omitempty" type:"Repeated"`
	// The collection of matching media assets.
	MediaInfos []*BatchGetMediasResponseBodyMediaInfos `json:"MediaInfos,omitempty" xml:"MediaInfos,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// ****63E8B7C7-4812-46AD-0FA56029AC86****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s BatchGetMediasResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBody) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBody) GetIgnoredList() []*string {
	return s.IgnoredList
}

func (s *BatchGetMediasResponseBody) GetMediaInfos() []*BatchGetMediasResponseBodyMediaInfos {
	return s.MediaInfos
}

func (s *BatchGetMediasResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchGetMediasResponseBody) SetIgnoredList(v []*string) *BatchGetMediasResponseBody {
	s.IgnoredList = v
	return s
}

func (s *BatchGetMediasResponseBody) SetMediaInfos(v []*BatchGetMediasResponseBodyMediaInfos) *BatchGetMediasResponseBody {
	s.MediaInfos = v
	return s
}

func (s *BatchGetMediasResponseBody) SetRequestId(v string) *BatchGetMediasResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchGetMediasResponseBody) Validate() error {
	if s.MediaInfos != nil {
		for _, item := range s.MediaInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetMediasResponseBodyMediaInfos struct {
	// The list of file information.
	FileInfoList []*BatchGetMediasResponseBodyMediaInfosFileInfoList `json:"FileInfoList,omitempty" xml:"FileInfoList,omitempty" type:"Repeated"`
	// The basic information of the media asset.
	MediaBasicInfo *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo `json:"MediaBasicInfo,omitempty" xml:"MediaBasicInfo,omitempty" type:"Struct"`
	// The dynamic data of the entity.
	MediaDynamicInfo *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo `json:"MediaDynamicInfo,omitempty" xml:"MediaDynamicInfo,omitempty" type:"Struct"`
	// The ID of the media asset.
	//
	// example:
	//
	// ******c48fb37407365d4f2cd8******
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The project ID.
	//
	// example:
	//
	// pd_123456
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfos) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfos) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfos) GetFileInfoList() []*BatchGetMediasResponseBodyMediaInfosFileInfoList {
	return s.FileInfoList
}

func (s *BatchGetMediasResponseBodyMediaInfos) GetMediaBasicInfo() *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	return s.MediaBasicInfo
}

func (s *BatchGetMediasResponseBodyMediaInfos) GetMediaDynamicInfo() *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo {
	return s.MediaDynamicInfo
}

func (s *BatchGetMediasResponseBodyMediaInfos) GetMediaId() *string {
	return s.MediaId
}

func (s *BatchGetMediasResponseBodyMediaInfos) GetProjectId() *string {
	return s.ProjectId
}

func (s *BatchGetMediasResponseBodyMediaInfos) SetFileInfoList(v []*BatchGetMediasResponseBodyMediaInfosFileInfoList) *BatchGetMediasResponseBodyMediaInfos {
	s.FileInfoList = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfos) SetMediaBasicInfo(v *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) *BatchGetMediasResponseBodyMediaInfos {
	s.MediaBasicInfo = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfos) SetMediaDynamicInfo(v *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) *BatchGetMediasResponseBodyMediaInfos {
	s.MediaDynamicInfo = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfos) SetMediaId(v string) *BatchGetMediasResponseBodyMediaInfos {
	s.MediaId = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfos) SetProjectId(v string) *BatchGetMediasResponseBodyMediaInfos {
	s.ProjectId = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfos) Validate() error {
	if s.FileInfoList != nil {
		for _, item := range s.FileInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MediaBasicInfo != nil {
		if err := s.MediaBasicInfo.Validate(); err != nil {
			return err
		}
	}
	if s.MediaDynamicInfo != nil {
		if err := s.MediaDynamicInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchGetMediasResponseBodyMediaInfosFileInfoList struct {
	// The information about the audio streams. A media asset may contain multiple audio streams.
	AudioStreamInfoList []*BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList `json:"AudioStreamInfoList,omitempty" xml:"AudioStreamInfoList,omitempty" type:"Repeated"`
	// The basic information of the file, including duration and size.
	FileBasicInfo *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo `json:"FileBasicInfo,omitempty" xml:"FileBasicInfo,omitempty" type:"Struct"`
	// The subtitle stream information. A media asset may contain multiple subtitle streams.
	SubtitleStreamInfoList []*BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList `json:"SubtitleStreamInfoList,omitempty" xml:"SubtitleStreamInfoList,omitempty" type:"Repeated"`
	// The video stream information. A media asset may contain multiple video streams.
	VideoStreamInfoList []*BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList `json:"VideoStreamInfoList,omitempty" xml:"VideoStreamInfoList,omitempty" type:"Repeated"`
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoList) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoList) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) GetAudioStreamInfoList() []*BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	return s.AudioStreamInfoList
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) GetFileBasicInfo() *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	return s.FileBasicInfo
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) GetSubtitleStreamInfoList() []*BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	return s.SubtitleStreamInfoList
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) GetVideoStreamInfoList() []*BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	return s.VideoStreamInfoList
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) SetAudioStreamInfoList(v []*BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) *BatchGetMediasResponseBodyMediaInfosFileInfoList {
	s.AudioStreamInfoList = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) SetFileBasicInfo(v *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) *BatchGetMediasResponseBodyMediaInfosFileInfoList {
	s.FileBasicInfo = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) SetSubtitleStreamInfoList(v []*BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) *BatchGetMediasResponseBodyMediaInfosFileInfoList {
	s.SubtitleStreamInfoList = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) SetVideoStreamInfoList(v []*BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) *BatchGetMediasResponseBodyMediaInfosFileInfoList {
	s.VideoStreamInfoList = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoList) Validate() error {
	if s.AudioStreamInfoList != nil {
		for _, item := range s.AudioStreamInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FileBasicInfo != nil {
		if err := s.FileBasicInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SubtitleStreamInfoList != nil {
		for _, item := range s.SubtitleStreamInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.VideoStreamInfoList != nil {
		for _, item := range s.VideoStreamInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList struct {
	// The bitrate of the file.
	//
	// example:
	//
	// 48236800
	Bitrate *string `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The channel layout.
	//
	// example:
	//
	// stereo
	ChannelLayout *string `json:"ChannelLayout,omitempty" xml:"ChannelLayout,omitempty"`
	// The number of channels.
	//
	// example:
	//
	// 2
	Channels *string `json:"Channels,omitempty" xml:"Channels,omitempty"`
	// The long name of the codec.
	//
	// example:
	//
	// AAC (Advanced Audio Coding)
	CodecLongName *string `json:"CodecLongName,omitempty" xml:"CodecLongName,omitempty"`
	// The short name of the codec.
	//
	// example:
	//
	// H264
	CodecName *string `json:"CodecName,omitempty" xml:"CodecName,omitempty"`
	// The tag of the codec.
	//
	// example:
	//
	// 0x6134706d
	CodecTag *string `json:"CodecTag,omitempty" xml:"CodecTag,omitempty"`
	// The tag string of the codec.
	//
	// example:
	//
	// mp4a
	CodecTagString *string `json:"CodecTagString,omitempty" xml:"CodecTagString,omitempty"`
	// The time base of the codec.
	//
	// example:
	//
	// 1/48000
	CodecTimeBase *string `json:"CodecTimeBase,omitempty" xml:"CodecTimeBase,omitempty"`
	// The duration of the file.
	//
	// example:
	//
	// 15
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The audio frame rate.
	//
	// example:
	//
	// 32
	Fps *string `json:"Fps,omitempty" xml:"Fps,omitempty"`
	// The index of the audio stream.
	//
	// example:
	//
	// 1
	Index *string `json:"Index,omitempty" xml:"Index,omitempty"`
	// The language.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The total number of frames.
	//
	// example:
	//
	// 32
	NumFrames *string `json:"NumFrames,omitempty" xml:"NumFrames,omitempty"`
	// The profile of the codec.
	//
	// example:
	//
	// High
	Profile *string `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The sample format.
	//
	// example:
	//
	// fltp
	SampleFmt *string `json:"SampleFmt,omitempty" xml:"SampleFmt,omitempty"`
	// The sample rate.
	//
	// example:
	//
	// 0.01
	SampleRate *string `json:"SampleRate,omitempty" xml:"SampleRate,omitempty"`
	// The start time.
	//
	// example:
	//
	// 1779850920
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The time base.
	//
	// example:
	//
	// 1/48000
	Timebase *string `json:"Timebase,omitempty" xml:"Timebase,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetBitrate() *string {
	return s.Bitrate
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetChannelLayout() *string {
	return s.ChannelLayout
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetChannels() *string {
	return s.Channels
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetCodecLongName() *string {
	return s.CodecLongName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetCodecName() *string {
	return s.CodecName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetCodecTag() *string {
	return s.CodecTag
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetCodecTagString() *string {
	return s.CodecTagString
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetCodecTimeBase() *string {
	return s.CodecTimeBase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetDuration() *string {
	return s.Duration
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetFps() *string {
	return s.Fps
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetIndex() *string {
	return s.Index
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetLang() *string {
	return s.Lang
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetNumFrames() *string {
	return s.NumFrames
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetProfile() *string {
	return s.Profile
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetSampleFmt() *string {
	return s.SampleFmt
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetSampleRate() *string {
	return s.SampleRate
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetStartTime() *string {
	return s.StartTime
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) GetTimebase() *string {
	return s.Timebase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetBitrate(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Bitrate = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetChannelLayout(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.ChannelLayout = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetChannels(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Channels = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetCodecLongName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.CodecLongName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetCodecName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.CodecName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetCodecTag(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.CodecTag = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetCodecTagString(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.CodecTagString = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetCodecTimeBase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.CodecTimeBase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetDuration(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Duration = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetFps(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Fps = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetIndex(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Index = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetLang(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Lang = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetNumFrames(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.NumFrames = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetProfile(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Profile = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetSampleFmt(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.SampleFmt = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetSampleRate(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.SampleRate = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetStartTime(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.StartTime = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) SetTimebase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList {
	s.Timebase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListAudioStreamInfoList) Validate() error {
	return dara.Validate(s)
}

type BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo struct {
	// The bitrate of the file.
	//
	// example:
	//
	// 30
	Bitrate *string `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The duration of the file.
	//
	// example:
	//
	// 200
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// example.mp4
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The size of the file in bytes.
	//
	// example:
	//
	// 191
	FileSize *string `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The status of the file.
	//
	// example:
	//
	// Normal
	FileStatus *string `json:"FileStatus,omitempty" xml:"FileStatus,omitempty"`
	// The type of the file.
	//
	// example:
	//
	// source_file
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The OSS URL of the file.
	//
	// example:
	//
	// http://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4?Expires=<ExpireTime>&OSSAccessKeyId=<OSSAccessKeyId>&Signature=<Signature>&security-token=<SecurityToken>
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The container format of the file.
	//
	// example:
	//
	// jpg
	FormatName *string `json:"FormatName,omitempty" xml:"FormatName,omitempty"`
	// The height of the video.
	//
	// example:
	//
	// 416
	Height *string `json:"Height,omitempty" xml:"Height,omitempty"`
	// The region where the file is stored.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The width of the video.
	//
	// example:
	//
	// 640
	Width *string `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetBitrate() *string {
	return s.Bitrate
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetDuration() *string {
	return s.Duration
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFileName() *string {
	return s.FileName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFileSize() *string {
	return s.FileSize
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFileStatus() *string {
	return s.FileStatus
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFileType() *string {
	return s.FileType
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFileUrl() *string {
	return s.FileUrl
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetFormatName() *string {
	return s.FormatName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetHeight() *string {
	return s.Height
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetRegion() *string {
	return s.Region
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) GetWidth() *string {
	return s.Width
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetBitrate(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.Bitrate = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetDuration(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.Duration = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFileName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FileName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFileSize(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FileSize = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFileStatus(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FileStatus = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFileType(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FileType = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFileUrl(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FileUrl = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetFormatName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.FormatName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetHeight(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.Height = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetRegion(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.Region = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) SetWidth(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo {
	s.Width = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListFileBasicInfo) Validate() error {
	return dara.Validate(s)
}

type BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList struct {
	// The long name of the codec.
	//
	// example:
	//
	// MOV text
	CodecLongName *string `json:"CodecLongName,omitempty" xml:"CodecLongName,omitempty"`
	// The short name of the codec.
	//
	// example:
	//
	// H264
	CodecName *string `json:"CodecName,omitempty" xml:"CodecName,omitempty"`
	// The tag of the codec.
	//
	// example:
	//
	// 0x67337874
	CodecTag *string `json:"CodecTag,omitempty" xml:"CodecTag,omitempty"`
	// The tag string of the codec.
	//
	// example:
	//
	// tx3g
	CodecTagString *string `json:"CodecTagString,omitempty" xml:"CodecTagString,omitempty"`
	// The time base of the codec.
	//
	// example:
	//
	// 0/1
	CodecTimeBase *string `json:"CodecTimeBase,omitempty" xml:"CodecTimeBase,omitempty"`
	// The duration of the file.
	//
	// example:
	//
	// 6
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The index of the audio stream.
	//
	// example:
	//
	// 1
	Index *string `json:"Index,omitempty" xml:"Index,omitempty"`
	// The language.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The start time.
	//
	// example:
	//
	// 1767953790
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The time base.
	//
	// example:
	//
	// 1/1000000
	Timebase *string `json:"Timebase,omitempty" xml:"Timebase,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetCodecLongName() *string {
	return s.CodecLongName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetCodecName() *string {
	return s.CodecName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetCodecTag() *string {
	return s.CodecTag
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetCodecTagString() *string {
	return s.CodecTagString
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetCodecTimeBase() *string {
	return s.CodecTimeBase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetDuration() *string {
	return s.Duration
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetIndex() *string {
	return s.Index
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetLang() *string {
	return s.Lang
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetStartTime() *string {
	return s.StartTime
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) GetTimebase() *string {
	return s.Timebase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetCodecLongName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.CodecLongName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetCodecName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.CodecName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetCodecTag(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.CodecTag = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetCodecTagString(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.CodecTagString = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetCodecTimeBase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.CodecTimeBase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetDuration(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.Duration = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetIndex(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.Index = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetLang(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.Lang = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetStartTime(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.StartTime = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) SetTimebase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList {
	s.Timebase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListSubtitleStreamInfoList) Validate() error {
	return dara.Validate(s)
}

type BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList struct {
	// The average frame rate.
	//
	// example:
	//
	// 10.0
	AvgFPS *string `json:"AvgFPS,omitempty" xml:"AvgFPS,omitempty"`
	// The bitrate of the file.
	//
	// example:
	//
	// 23736607
	Bitrate *string `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The long name of the codec.
	//
	// example:
	//
	// H.264 / AVC / MPEG-4 AVC / MPEG-4 part 10
	CodecLongName *string `json:"CodecLongName,omitempty" xml:"CodecLongName,omitempty"`
	// The short name of the codec.
	//
	// example:
	//
	// H264
	CodecName *string `json:"CodecName,omitempty" xml:"CodecName,omitempty"`
	// The tag of the codec.
	//
	// example:
	//
	// 0x31637661
	CodecTag *string `json:"CodecTag,omitempty" xml:"CodecTag,omitempty"`
	// The tag string of the codec.
	//
	// example:
	//
	// avc1
	CodecTagString *string `json:"CodecTagString,omitempty" xml:"CodecTagString,omitempty"`
	// The time base of the codec.
	//
	// example:
	//
	// 1/20
	CodecTimeBase *string `json:"CodecTimeBase,omitempty" xml:"CodecTimeBase,omitempty"`
	// The display aspect ratio.
	//
	// example:
	//
	// 1:1
	Dar *string `json:"Dar,omitempty" xml:"Dar,omitempty"`
	// The duration of the file.
	//
	// example:
	//
	// 6
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The video frame rate.
	//
	// example:
	//
	// 10.0
	Fps *string `json:"Fps,omitempty" xml:"Fps,omitempty"`
	// Specifies whether B-frames are present.
	//
	// example:
	//
	// 2
	HasBFrames *string `json:"HasBFrames,omitempty" xml:"HasBFrames,omitempty"`
	// The height of the video.
	//
	// example:
	//
	// 0
	Height *string `json:"Height,omitempty" xml:"Height,omitempty"`
	// The video stream index.
	//
	// example:
	//
	// 1
	Index *string `json:"Index,omitempty" xml:"Index,omitempty"`
	// The language.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The encoding level.
	//
	// example:
	//
	// loose
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The total number of frames.
	//
	// example:
	//
	// 5184
	NbFrames *string `json:"Nb_frames,omitempty" xml:"Nb_frames,omitempty"`
	// The total number of frames.
	//
	// example:
	//
	// 10
	NumFrames *string `json:"NumFrames,omitempty" xml:"NumFrames,omitempty"`
	// The pixel format.
	//
	// example:
	//
	// yuv420p
	PixFmt *string `json:"PixFmt,omitempty" xml:"PixFmt,omitempty"`
	// The profile of the codec.
	//
	// example:
	//
	// High
	Profile *string `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The rotation.
	//
	// example:
	//
	// 270
	Rotate *string `json:"Rotate,omitempty" xml:"Rotate,omitempty"`
	// The sample aspect ratio.
	//
	// example:
	//
	// 1:1
	Sar *string `json:"Sar,omitempty" xml:"Sar,omitempty"`
	// The start time.
	//
	// example:
	//
	// 1779850920
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The time base.
	//
	// example:
	//
	// 1/10240
	Timebase *string `json:"Timebase,omitempty" xml:"Timebase,omitempty"`
	// The width of the video.
	//
	// example:
	//
	// 720
	Width *string `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetAvgFPS() *string {
	return s.AvgFPS
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetBitrate() *string {
	return s.Bitrate
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetCodecLongName() *string {
	return s.CodecLongName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetCodecName() *string {
	return s.CodecName
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetCodecTag() *string {
	return s.CodecTag
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetCodecTagString() *string {
	return s.CodecTagString
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetCodecTimeBase() *string {
	return s.CodecTimeBase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetDar() *string {
	return s.Dar
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetDuration() *string {
	return s.Duration
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetFps() *string {
	return s.Fps
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetHasBFrames() *string {
	return s.HasBFrames
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetHeight() *string {
	return s.Height
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetIndex() *string {
	return s.Index
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetLang() *string {
	return s.Lang
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetLevel() *string {
	return s.Level
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetNbFrames() *string {
	return s.NbFrames
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetNumFrames() *string {
	return s.NumFrames
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetPixFmt() *string {
	return s.PixFmt
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetProfile() *string {
	return s.Profile
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetRotate() *string {
	return s.Rotate
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetSar() *string {
	return s.Sar
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetStartTime() *string {
	return s.StartTime
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetTimebase() *string {
	return s.Timebase
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) GetWidth() *string {
	return s.Width
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetAvgFPS(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.AvgFPS = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetBitrate(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Bitrate = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetCodecLongName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.CodecLongName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetCodecName(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.CodecName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetCodecTag(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.CodecTag = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetCodecTagString(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.CodecTagString = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetCodecTimeBase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.CodecTimeBase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetDar(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Dar = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetDuration(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Duration = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetFps(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Fps = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetHasBFrames(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.HasBFrames = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetHeight(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Height = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetIndex(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Index = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetLang(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Lang = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetLevel(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Level = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetNbFrames(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.NbFrames = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetNumFrames(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.NumFrames = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetPixFmt(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.PixFmt = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetProfile(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Profile = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetRotate(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Rotate = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetSar(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Sar = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetStartTime(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.StartTime = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetTimebase(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Timebase = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) SetWidth(v string) *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList {
	s.Width = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosFileInfoListVideoStreamInfoList) Validate() error {
	return dara.Validate(s)
}

type BatchGetMediasResponseBodyMediaInfosMediaBasicInfo struct {
	// The ID of the category.
	//
	// example:
	//
	// 814
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The name of the category.
	//
	// example:
	//
	// scenery
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
	// The URL of the cover image.
	//
	// example:
	//
	// https://dtlive-bj.oss-cn-beijing.aliyuncs.com/cover/01e1271d-ff4f-4689-9c20-e1df81486859_open_live_cover.jpg
	CoverURL *string `json:"CoverURL,omitempty" xml:"CoverURL,omitempty"`
	// The time when the media asset was created.
	//
	// example:
	//
	// 2020-12-26T04:11:08Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the media asset.
	//
	// example:
	//
	// sample_description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The URL of the media asset to be registered in the corresponding system.
	//
	// example:
	//
	// https://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4
	InputURL *string `json:"InputURL,omitempty" xml:"InputURL,omitempty"`
	// The ID of the media asset.
	//
	// example:
	//
	// *****64623a94eca8516569c8f*****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The tags of the media asset.
	//
	// example:
	//
	// tag1，tag2
	MediaTags *string `json:"MediaTags,omitempty" xml:"MediaTags,omitempty"`
	// The media type of the media asset.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The time when the media asset was last modified.
	//
	// example:
	//
	// 2021-01-08T16:52:04Z
	ModifiedTime *string `json:"ModifiedTime,omitempty" xml:"ModifiedTime,omitempty"`
	// The custom unique identifiers defined by the customer.
	//
	// example:
	//
	// md435****36754
	ReferenceId *string `json:"ReferenceId,omitempty" xml:"ReferenceId,omitempty"`
	// The snapshots.
	//
	// example:
	//
	// []
	Snapshots *string `json:"Snapshots,omitempty" xml:"Snapshots,omitempty"`
	// The source of the media asset.
	//
	// example:
	//
	// oss
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The sprite images.
	//
	// example:
	//
	// [{"bucket":"example-bucket","count":"32","iceJobId":"******83ec44d58b2069def2e******","location":"oss-cn-shanghai","snapshotRegular":"example/example-{Count}.jpg","spriteRegular":"example/example-{TileCount}.jpg","templateId":"******e438b14ff39293eaec25******","tileCount":"1"}]
	SpriteImages *string `json:"SpriteImages,omitempty" xml:"SpriteImages,omitempty"`
	// The status of the media asset.
	//
	// example:
	//
	// Normal
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The title of the media asset.
	//
	// example:
	//
	// title
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The user data.
	//
	// example:
	//
	// {}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetCategoryName() *string {
	return s.CategoryName
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetCoverURL() *string {
	return s.CoverURL
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetDescription() *string {
	return s.Description
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetInputURL() *string {
	return s.InputURL
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetMediaId() *string {
	return s.MediaId
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetMediaTags() *string {
	return s.MediaTags
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetMediaType() *string {
	return s.MediaType
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetModifiedTime() *string {
	return s.ModifiedTime
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetReferenceId() *string {
	return s.ReferenceId
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetSnapshots() *string {
	return s.Snapshots
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetSource() *string {
	return s.Source
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetSpriteImages() *string {
	return s.SpriteImages
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetStatus() *string {
	return s.Status
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetTitle() *string {
	return s.Title
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) GetUserData() *string {
	return s.UserData
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetCategoryId(v int64) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.CategoryId = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetCategoryName(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.CategoryName = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetCoverURL(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.CoverURL = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetCreateTime(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.CreateTime = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetDescription(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.Description = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetInputURL(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.InputURL = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetMediaId(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.MediaId = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetMediaTags(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.MediaTags = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetMediaType(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.MediaType = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetModifiedTime(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.ModifiedTime = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetReferenceId(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.ReferenceId = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetSnapshots(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.Snapshots = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetSource(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.Source = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetSpriteImages(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.SpriteImages = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetStatus(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.Status = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetTitle(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.Title = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) SetUserData(v string) *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo {
	s.UserData = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaBasicInfo) Validate() error {
	return dara.Validate(s)
}

type BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo struct {
	// The dynamic metadata.
	DynamicMetaData *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData `json:"DynamicMetaData,omitempty" xml:"DynamicMetaData,omitempty" type:"Struct"`
}

func (s BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) GetDynamicMetaData() *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData {
	return s.DynamicMetaData
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) SetDynamicMetaData(v *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo {
	s.DynamicMetaData = v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfo) Validate() error {
	if s.DynamicMetaData != nil {
		if err := s.DynamicMetaData.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData struct {
	// The content of the dynamic metadata.
	//
	// example:
	//
	// 05D92F7EE52363AE3C95FB23EC56611929613720
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
}

func (s BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) GoString() string {
	return s.String()
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) GetData() *string {
	return s.Data
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) SetData(v string) *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData {
	s.Data = &v
	return s
}

func (s *BatchGetMediasResponseBodyMediaInfosMediaDynamicInfoDynamicMetaData) Validate() error {
	return dara.Validate(s)
}
