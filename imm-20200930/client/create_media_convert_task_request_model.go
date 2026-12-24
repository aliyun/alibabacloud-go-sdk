// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMediaConvertTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlignmentIndex(v int32) *CreateMediaConvertTaskRequest
	GetAlignmentIndex() *int32
	SetCredentialConfig(v *CredentialConfig) *CreateMediaConvertTaskRequest
	GetCredentialConfig() *CredentialConfig
	SetNotification(v *Notification) *CreateMediaConvertTaskRequest
	GetNotification() *Notification
	SetProjectName(v string) *CreateMediaConvertTaskRequest
	GetProjectName() *string
	SetSources(v []*CreateMediaConvertTaskRequestSources) *CreateMediaConvertTaskRequest
	GetSources() []*CreateMediaConvertTaskRequestSources
	SetTags(v map[string]interface{}) *CreateMediaConvertTaskRequest
	GetTags() map[string]interface{}
	SetTargetGroups(v []*CreateMediaConvertTaskRequestTargetGroups) *CreateMediaConvertTaskRequest
	GetTargetGroups() []*CreateMediaConvertTaskRequestTargetGroups
	SetTargets(v []*CreateMediaConvertTaskRequestTargets) *CreateMediaConvertTaskRequest
	GetTargets() []*CreateMediaConvertTaskRequestTargets
	SetUserData(v string) *CreateMediaConvertTaskRequest
	GetUserData() *string
}

type CreateMediaConvertTaskRequest struct {
	// The index of the primary media file in the concatenation list during media concatenation. The primary media file provides the default transcoding parameters such as resolution and frame rate in Video and Audio. Default value: 0, which aligns with the first media file in the concatenation list.
	//
	// example:
	//
	// 0
	AlignmentIndex *int32 `json:"AlignmentIndex,omitempty" xml:"AlignmentIndex,omitempty"`
	// **Leave this parameter empty unless otherwise required.**
	//
	// The chained authorization configurations. For more information, see [Use chained authorization to access resources of other entities](https://help.aliyun.com/document_detail/465340.html).
	CredentialConfig *CredentialConfig `json:"CredentialConfig,omitempty" xml:"CredentialConfig,omitempty"`
	// The message notification configurations. For more information, click Notification. For the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html).
	Notification *Notification `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The list of media files. If the list contains more than one element, the concatenation feature is enabled. The concatenation order is the same as the order of the input video file URIs.
	//
	// This parameter is required.
	Sources []*CreateMediaConvertTaskRequestSources `json:"Sources,omitempty" xml:"Sources,omitempty" type:"Repeated"`
	// The custom tags used to search and filter asynchronous tasks.
	//
	// example:
	//
	// {"test":"val1"}
	Tags map[string]interface{} `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The list of media packaging tasks. Input media files are converted and packaged into HLS outputs. Each TargetGroup corresponds to an HLS Master Playlist. Multiple tasks can be configured.
	TargetGroups []*CreateMediaConvertTaskRequestTargetGroups `json:"TargetGroups,omitempty" xml:"TargetGroups,omitempty" type:"Repeated"`
	// The list of media processing tasks. Multiple tasks can be configured.
	Targets []*CreateMediaConvertTaskRequestTargets `json:"Targets,omitempty" xml:"Targets,omitempty" type:"Repeated"`
	// The custom user information. This information is returned in asynchronous message notifications to help you associate and process message notifications in your system. Maximum length: 2048 bytes.
	//
	// example:
	//
	// {"ID": "testuid","Name": "test-user","Avatar": "http://test.com/testuid"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s CreateMediaConvertTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequest) GetAlignmentIndex() *int32 {
	return s.AlignmentIndex
}

func (s *CreateMediaConvertTaskRequest) GetCredentialConfig() *CredentialConfig {
	return s.CredentialConfig
}

func (s *CreateMediaConvertTaskRequest) GetNotification() *Notification {
	return s.Notification
}

func (s *CreateMediaConvertTaskRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateMediaConvertTaskRequest) GetSources() []*CreateMediaConvertTaskRequestSources {
	return s.Sources
}

func (s *CreateMediaConvertTaskRequest) GetTags() map[string]interface{} {
	return s.Tags
}

func (s *CreateMediaConvertTaskRequest) GetTargetGroups() []*CreateMediaConvertTaskRequestTargetGroups {
	return s.TargetGroups
}

func (s *CreateMediaConvertTaskRequest) GetTargets() []*CreateMediaConvertTaskRequestTargets {
	return s.Targets
}

func (s *CreateMediaConvertTaskRequest) GetUserData() *string {
	return s.UserData
}

func (s *CreateMediaConvertTaskRequest) SetAlignmentIndex(v int32) *CreateMediaConvertTaskRequest {
	s.AlignmentIndex = &v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetCredentialConfig(v *CredentialConfig) *CreateMediaConvertTaskRequest {
	s.CredentialConfig = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetNotification(v *Notification) *CreateMediaConvertTaskRequest {
	s.Notification = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetProjectName(v string) *CreateMediaConvertTaskRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetSources(v []*CreateMediaConvertTaskRequestSources) *CreateMediaConvertTaskRequest {
	s.Sources = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetTags(v map[string]interface{}) *CreateMediaConvertTaskRequest {
	s.Tags = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetTargetGroups(v []*CreateMediaConvertTaskRequestTargetGroups) *CreateMediaConvertTaskRequest {
	s.TargetGroups = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetTargets(v []*CreateMediaConvertTaskRequestTargets) *CreateMediaConvertTaskRequest {
	s.Targets = v
	return s
}

func (s *CreateMediaConvertTaskRequest) SetUserData(v string) *CreateMediaConvertTaskRequest {
	s.UserData = &v
	return s
}

func (s *CreateMediaConvertTaskRequest) Validate() error {
	if s.CredentialConfig != nil {
		if err := s.CredentialConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Notification != nil {
		if err := s.Notification.Validate(); err != nil {
			return err
		}
	}
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TargetGroups != nil {
		for _, item := range s.TargetGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateMediaConvertTaskRequestSources struct {
	// The alignment policy for adding audio and video streams. Valid values:
	//
	// - false (default): No alignment.
	//
	// - loop: Loops audio and video content for alignment.
	//
	// - pad: Aligns video by padding silent frames and black frames.
	//
	// > - This parameter is valid only when the Attached parameter is set to true.
	//
	// example:
	//
	// false
	AlignMode *string `json:"AlignMode,omitempty" xml:"AlignMode,omitempty"`
	// Specifies whether to add the current source media file as a synchronously played audio or video stream to the output media file. Default value: false.
	//
	// > - The Attached parameter of the source pointed to by the AlignmentIndex parameter cannot be set to true.
	//
	// example:
	//
	// false
	Attached *bool `json:"Attached,omitempty" xml:"Attached,omitempty"`
	// Specifies whether to disable the audio in the source media file. Valid values:
	//
	// - true: Disabled.
	//
	// - false (default): Not disabled.
	//
	// example:
	//
	// false
	DisableAudio *bool `json:"DisableAudio,omitempty" xml:"DisableAudio,omitempty"`
	// Specifies whether to disable the video in the source media file. Valid values:
	//
	// - true: Disabled.
	//
	// - false (default): Not disabled.
	//
	// example:
	//
	// false
	DisableVideo *bool `json:"DisableVideo,omitempty" xml:"DisableVideo,omitempty"`
	// The duration of media transcoding, in seconds. Default value: 0, which indicates transcoding until the end of the video.
	//
	// example:
	//
	// 0
	Duration *float64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The start time of media transcoding, in seconds. Valid values:
	//
	// - 0 (default): Transcoding starts from the beginning of the media.
	//
	// - n (greater than 0): Transcoding starts n seconds after the beginning of the media.
	//
	// example:
	//
	// 0
	StartTime *float64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The list of subtitles to add. Default value: empty.
	Subtitles []*CreateMediaConvertTaskRequestSourcesSubtitles `json:"Subtitles,omitempty" xml:"Subtitles,omitempty" type:"Repeated"`
	// The OSS URL format is `oss://${Bucket}/${Object}`, where `${Bucket}` is the name of the OSS bucket in the same area as the current project, and `${Object}` is the full path of the file including the file name extension.
	//
	// example:
	//
	// oss://test-bucket/test-object
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateMediaConvertTaskRequestSources) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestSources) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestSources) GetAlignMode() *string {
	return s.AlignMode
}

func (s *CreateMediaConvertTaskRequestSources) GetAttached() *bool {
	return s.Attached
}

func (s *CreateMediaConvertTaskRequestSources) GetDisableAudio() *bool {
	return s.DisableAudio
}

func (s *CreateMediaConvertTaskRequestSources) GetDisableVideo() *bool {
	return s.DisableVideo
}

func (s *CreateMediaConvertTaskRequestSources) GetDuration() *float64 {
	return s.Duration
}

func (s *CreateMediaConvertTaskRequestSources) GetStartTime() *float64 {
	return s.StartTime
}

func (s *CreateMediaConvertTaskRequestSources) GetSubtitles() []*CreateMediaConvertTaskRequestSourcesSubtitles {
	return s.Subtitles
}

func (s *CreateMediaConvertTaskRequestSources) GetURI() *string {
	return s.URI
}

func (s *CreateMediaConvertTaskRequestSources) SetAlignMode(v string) *CreateMediaConvertTaskRequestSources {
	s.AlignMode = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetAttached(v bool) *CreateMediaConvertTaskRequestSources {
	s.Attached = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetDisableAudio(v bool) *CreateMediaConvertTaskRequestSources {
	s.DisableAudio = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetDisableVideo(v bool) *CreateMediaConvertTaskRequestSources {
	s.DisableVideo = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetDuration(v float64) *CreateMediaConvertTaskRequestSources {
	s.Duration = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetStartTime(v float64) *CreateMediaConvertTaskRequestSources {
	s.StartTime = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetSubtitles(v []*CreateMediaConvertTaskRequestSourcesSubtitles) *CreateMediaConvertTaskRequestSources {
	s.Subtitles = v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) SetURI(v string) *CreateMediaConvertTaskRequestSources {
	s.URI = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSources) Validate() error {
	if s.Subtitles != nil {
		for _, item := range s.Subtitles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateMediaConvertTaskRequestSourcesSubtitles struct {
	// The subtitle language. The reference standard is ISO 639-2. Default value: empty.
	//
	// example:
	//
	// eng
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The subtitle delay time, in seconds. Default value: 0.
	//
	// example:
	//
	// 10.5
	TimeOffset *float64 `json:"TimeOffset,omitempty" xml:"TimeOffset,omitempty"`
	// The OSS URL format is `oss://${Bucket}/${Object}`, where `${Bucket}` is the name of the OSS bucket in the same area as the current project, and `${Object}` is the full path of the file including the file name extension.
	//
	// Supported subtitle formats: srt, vtt, mov_text, ass, dvd_sub, and pgs.
	//
	// example:
	//
	// oss://test-bucket/test-object
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateMediaConvertTaskRequestSourcesSubtitles) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestSourcesSubtitles) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) GetLanguage() *string {
	return s.Language
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) GetTimeOffset() *float64 {
	return s.TimeOffset
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) GetURI() *string {
	return s.URI
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) SetLanguage(v string) *CreateMediaConvertTaskRequestSourcesSubtitles {
	s.Language = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) SetTimeOffset(v float64) *CreateMediaConvertTaskRequestSourcesSubtitles {
	s.TimeOffset = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) SetURI(v string) *CreateMediaConvertTaskRequestSourcesSubtitles {
	s.URI = &v
	return s
}

func (s *CreateMediaConvertTaskRequestSourcesSubtitles) Validate() error {
	return dara.Validate(s)
}

type CreateMediaConvertTaskRequestTargetGroups struct {
	// The list of media packaging subtasks. Each Target corresponds to a variant stream (#EXT-X-STREAM-INF) in the HLS Master Playlist and generates the corresponding HLS Media Playlist.
	Targets []*CreateMediaConvertTaskRequestTargetGroupsTargets `json:"Targets,omitempty" xml:"Targets,omitempty" type:"Repeated"`
	// The OSS address of the HLS Master Playlist file output by the packaging task.
	//
	// example:
	//
	// oss://test-bucket/test-object/master.m3u8
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateMediaConvertTaskRequestTargetGroups) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetGroups) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetGroups) GetTargets() []*CreateMediaConvertTaskRequestTargetGroupsTargets {
	return s.Targets
}

func (s *CreateMediaConvertTaskRequestTargetGroups) GetURI() *string {
	return s.URI
}

func (s *CreateMediaConvertTaskRequestTargetGroups) SetTargets(v []*CreateMediaConvertTaskRequestTargetGroupsTargets) *CreateMediaConvertTaskRequestTargetGroups {
	s.Targets = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroups) SetURI(v string) *CreateMediaConvertTaskRequestTargetGroups {
	s.URI = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroups) Validate() error {
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateMediaConvertTaskRequestTargetGroupsTargets struct {
	// The audio processing parameter settings.
	//
	// 	Notice: If Audio is empty, the first audio stream (if any) is directly copied to the output file.
	//
	// </notice>
	Audio *TargetAudio `json:"Audio,omitempty" xml:"Audio,omitempty"`
	// The packaging container type. Only mp4 and ts are supported.
	//
	// example:
	//
	// mp4
	Container *string `json:"Container,omitempty" xml:"Container,omitempty"`
	// The media packaging configurations.
	Segment *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment `json:"Segment,omitempty" xml:"Segment,omitempty" type:"Struct"`
	// The media playback speed setting. Valid values: [0.5, 1.0]. Default value: 1.0.
	//
	// > The ratio of the default playback speed of the transcoded media file to that of the source media file. This is not speed-adjusted transcoding.
	//
	// example:
	//
	// 1.0
	Speed *float32 `json:"Speed,omitempty" xml:"Speed,omitempty"`
	// Specifies whether to remove metadata. Default value: false.
	StripMetadata *bool `json:"StripMetadata,omitempty" xml:"StripMetadata,omitempty"`
	// The subtitle processing parameter settings.
	//
	// 	Notice: You must use the Subtitle.ExtractSubtitle parameter to package subtitle streams. The Subtitle.ExtractSubtitle.URI must be in the same directory as TargetGroups.URI or in its subdirectory. Subtitle.ExtractSubtitle.Format must be set to vtt. You only need to configure this in one Target to package all subtitle streams.
	Subtitle *TargetSubtitle `json:"Subtitle,omitempty" xml:"Subtitle,omitempty"`
	// The OSS address of the HLS Media Playlist file output by the packaging subtask.
	//
	// 	Notice: This URI must be in the same directory as or a subdirectory of TargetGroups.URI.
	//
	// example:
	//
	// oss://test-bucket/test-target-object.mp4
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
	// The video processing parameter settings.
	//
	// 	Notice: If Video is empty, the first video stream (if any) is directly copied to the output file.
	//
	// </notice>
	Video *TargetVideo `json:"Video,omitempty" xml:"Video,omitempty"`
}

func (s CreateMediaConvertTaskRequestTargetGroupsTargets) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetGroupsTargets) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetAudio() *TargetAudio {
	return s.Audio
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetContainer() *string {
	return s.Container
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetSegment() *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment {
	return s.Segment
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetSpeed() *float32 {
	return s.Speed
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetStripMetadata() *bool {
	return s.StripMetadata
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetSubtitle() *TargetSubtitle {
	return s.Subtitle
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetURI() *string {
	return s.URI
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) GetVideo() *TargetVideo {
	return s.Video
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetAudio(v *TargetAudio) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Audio = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetContainer(v string) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Container = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetSegment(v *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Segment = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetSpeed(v float32) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Speed = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetStripMetadata(v bool) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.StripMetadata = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetSubtitle(v *TargetSubtitle) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Subtitle = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetURI(v string) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.URI = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) SetVideo(v *TargetVideo) *CreateMediaConvertTaskRequestTargetGroupsTargets {
	s.Video = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargets) Validate() error {
	if s.Audio != nil {
		if err := s.Audio.Validate(); err != nil {
			return err
		}
	}
	if s.Segment != nil {
		if err := s.Segment.Validate(); err != nil {
			return err
		}
	}
	if s.Subtitle != nil {
		if err := s.Subtitle.Validate(); err != nil {
			return err
		}
	}
	if s.Video != nil {
		if err := s.Video.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMediaConvertTaskRequestTargetGroupsTargetsSegment struct {
	// The segment duration, in seconds.
	//
	// example:
	//
	// 30
	Duration *float64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The media packaging format. Only hls is supported.
	//
	// example:
	//
	// hls
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The start number of segments. Default value: 0.
	//
	// example:
	//
	// 5
	StartNumber *int32 `json:"StartNumber,omitempty" xml:"StartNumber,omitempty"`
}

func (s CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) GetDuration() *float64 {
	return s.Duration
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) GetFormat() *string {
	return s.Format
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) GetStartNumber() *int32 {
	return s.StartNumber
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) SetDuration(v float64) *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment {
	s.Duration = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) SetFormat(v string) *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment {
	s.Format = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) SetStartNumber(v int32) *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment {
	s.StartNumber = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetGroupsTargetsSegment) Validate() error {
	return dara.Validate(s)
}

type CreateMediaConvertTaskRequestTargets struct {
	// The cover image retention configurations. By default, cover images are not retained.
	//
	// 	Notice: Cover images can be retained only when Container is set to mp4 or mkv.
	AttachedPicture *CreateMediaConvertTaskRequestTargetsAttachedPicture `json:"AttachedPicture,omitempty" xml:"AttachedPicture,omitempty" type:"Struct"`
	// The audio processing parameter settings.
	//
	// 	Notice: If Audio is empty, the first audio stream (if any) is directly copied to the output file.
	//
	// </notice>
	Audio *TargetAudio `json:"Audio,omitempty" xml:"Audio,omitempty"`
	// The media container type. Valid values:
	//
	// - Audio and video containers: mp4, mkv, mov, asf, avi, mxf, ts, and flv.
	//
	// - Audio containers: mp3, aac, flac, oga, ac3, and opus.
	//
	// 	Notice: The Container and URI parameters must be set at the same time. If you only extract subtitles, extract frames, generate sprite images, or convert media to animated images, you must set both Container and URI to null. In this case, parameters such as Segment, Video, Audio, and Speed are invalid.
	//
	// </notice>
	//
	// example:
	//
	// mp4
	Container *string `json:"Container,omitempty" xml:"Container,omitempty"`
	// The data stream retention configurations. By default, data streams are not retained.
	//
	// 	Notice: Data streams can be retained only when Container is set to mp4.
	Data *CreateMediaConvertTaskRequestTargetsData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The parameter settings for frame capture, sprite snapshot capture, and animated image generation.
	Image *TargetImage `json:"Image,omitempty" xml:"Image,omitempty"`
	// The media segmentation settings. By default, segmentation is not performed.
	Segment *CreateMediaConvertTaskRequestTargetsSegment `json:"Segment,omitempty" xml:"Segment,omitempty" type:"Struct"`
	// The media playback speed setting. Valid values: [0.5, 1.0]. Default value: 1.0.
	//
	// > The ratio of the default playback speed of the transcoded media file to that of the source media file. This is not speed-adjusted transcoding.
	//
	// example:
	//
	// 1.0
	Speed *float32 `json:"Speed,omitempty" xml:"Speed,omitempty"`
	// Specifies whether to remove metadata such as `title` and `album` from the media file. Default value: false.
	StripMetadata *bool `json:"StripMetadata,omitempty" xml:"StripMetadata,omitempty"`
	// The subtitle processing parameter settings.
	//
	// 	Notice: If Subtitle is empty, the first subtitle stream (if any) is directly copied to the output file.
	//
	// </notice>
	Subtitle *TargetSubtitle `json:"Subtitle,omitempty" xml:"Subtitle,omitempty"`
	// The OSS URL of the media transcoding output file.
	//
	// The OSS URL format is `oss://${Bucket}/${Object}`, where `${Bucket}` is the name of the OSS bucket in the same region as the current project, and `${Object}` is the full path of the file including the file extension.
	//
	// - If **URI*	- has file name extension, the OSS URL of the transcoded media file is the same as **URI**. If multiple output files are generated, they may overwrite each other.
	//
	// - If **URI*	- does not have file name extension, the OSS URL of the transcoded media file is determined by the **URI**, **Container**, and **Segment*	- parameters. For example, if **URI*	- is `oss://examplebucket/outputVideo`:
	//
	//    - If **Container*	- is `mp4` and **Segment*	- is empty, the OSS URL of the generated media file is `oss://examplebucket/outputVideo.mp4`.
	//
	//    - If **Container*	- is `ts` and **Format*	- in **Segment*	- is `hls`, an m3u8 file with the OSS URL `oss://examplebucket/outputVideo.m3u8` and multiple ts files with the `oss://examplebucket/outputVideo` prefix are generated.
	//
	// example:
	//
	// oss://test-bucket/test-target-object.mp4
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
	// The video processing parameter settings.
	//
	// 	Notice: If Video is empty, the first video stream (if any) is directly copied to the output file.
	//
	// </notice>
	Video *TargetVideo `json:"Video,omitempty" xml:"Video,omitempty"`
}

func (s CreateMediaConvertTaskRequestTargets) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargets) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargets) GetAttachedPicture() *CreateMediaConvertTaskRequestTargetsAttachedPicture {
	return s.AttachedPicture
}

func (s *CreateMediaConvertTaskRequestTargets) GetAudio() *TargetAudio {
	return s.Audio
}

func (s *CreateMediaConvertTaskRequestTargets) GetContainer() *string {
	return s.Container
}

func (s *CreateMediaConvertTaskRequestTargets) GetData() *CreateMediaConvertTaskRequestTargetsData {
	return s.Data
}

func (s *CreateMediaConvertTaskRequestTargets) GetImage() *TargetImage {
	return s.Image
}

func (s *CreateMediaConvertTaskRequestTargets) GetSegment() *CreateMediaConvertTaskRequestTargetsSegment {
	return s.Segment
}

func (s *CreateMediaConvertTaskRequestTargets) GetSpeed() *float32 {
	return s.Speed
}

func (s *CreateMediaConvertTaskRequestTargets) GetStripMetadata() *bool {
	return s.StripMetadata
}

func (s *CreateMediaConvertTaskRequestTargets) GetSubtitle() *TargetSubtitle {
	return s.Subtitle
}

func (s *CreateMediaConvertTaskRequestTargets) GetURI() *string {
	return s.URI
}

func (s *CreateMediaConvertTaskRequestTargets) GetVideo() *TargetVideo {
	return s.Video
}

func (s *CreateMediaConvertTaskRequestTargets) SetAttachedPicture(v *CreateMediaConvertTaskRequestTargetsAttachedPicture) *CreateMediaConvertTaskRequestTargets {
	s.AttachedPicture = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetAudio(v *TargetAudio) *CreateMediaConvertTaskRequestTargets {
	s.Audio = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetContainer(v string) *CreateMediaConvertTaskRequestTargets {
	s.Container = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetData(v *CreateMediaConvertTaskRequestTargetsData) *CreateMediaConvertTaskRequestTargets {
	s.Data = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetImage(v *TargetImage) *CreateMediaConvertTaskRequestTargets {
	s.Image = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetSegment(v *CreateMediaConvertTaskRequestTargetsSegment) *CreateMediaConvertTaskRequestTargets {
	s.Segment = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetSpeed(v float32) *CreateMediaConvertTaskRequestTargets {
	s.Speed = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetStripMetadata(v bool) *CreateMediaConvertTaskRequestTargets {
	s.StripMetadata = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetSubtitle(v *TargetSubtitle) *CreateMediaConvertTaskRequestTargets {
	s.Subtitle = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetURI(v string) *CreateMediaConvertTaskRequestTargets {
	s.URI = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) SetVideo(v *TargetVideo) *CreateMediaConvertTaskRequestTargets {
	s.Video = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargets) Validate() error {
	if s.AttachedPicture != nil {
		if err := s.AttachedPicture.Validate(); err != nil {
			return err
		}
	}
	if s.Audio != nil {
		if err := s.Audio.Validate(); err != nil {
			return err
		}
	}
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	if s.Image != nil {
		if err := s.Image.Validate(); err != nil {
			return err
		}
	}
	if s.Segment != nil {
		if err := s.Segment.Validate(); err != nil {
			return err
		}
	}
	if s.Subtitle != nil {
		if err := s.Subtitle.Validate(); err != nil {
			return err
		}
	}
	if s.Video != nil {
		if err := s.Video.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMediaConvertTaskRequestTargetsAttachedPicture struct {
	// The list of index numbers of the source file cover images to be processed. A null value (default) indicates that no cover images are retained. An index number of -1 indicates that all cover images are retained.
	//
	// - Example: [0,1] processes the cover images with index numbers 0 and 1; [1] processes the cover image with index number 1; [-1] processes all cover images.
	//
	// > Only cover images with existing index numbers are processed. If the cover image corresponding to an index number does not exist, the index number is ignored.
	Stream []*int32 `json:"Stream,omitempty" xml:"Stream,omitempty" type:"Repeated"`
}

func (s CreateMediaConvertTaskRequestTargetsAttachedPicture) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetsAttachedPicture) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetsAttachedPicture) GetStream() []*int32 {
	return s.Stream
}

func (s *CreateMediaConvertTaskRequestTargetsAttachedPicture) SetStream(v []*int32) *CreateMediaConvertTaskRequestTargetsAttachedPicture {
	s.Stream = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetsAttachedPicture) Validate() error {
	return dara.Validate(s)
}

type CreateMediaConvertTaskRequestTargetsData struct {
	// The list of index numbers of the source file data streams to be processed. A null value (default) indicates that no data streams are retained. An index number of -1 indicates that all data streams are retained.
	//
	// - Example: [0,1] processes the data streams with index numbers 0 and 1; [1] processes the data stream with index number 1; [-1] processes all data streams.
	//
	// > Only data streams with existing index numbers are processed. If the data stream corresponding to an index number does not exist, the index number is ignored.
	Stream []*int32 `json:"Stream,omitempty" xml:"Stream,omitempty" type:"Repeated"`
}

func (s CreateMediaConvertTaskRequestTargetsData) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetsData) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetsData) GetStream() []*int32 {
	return s.Stream
}

func (s *CreateMediaConvertTaskRequestTargetsData) SetStream(v []*int32) *CreateMediaConvertTaskRequestTargetsData {
	s.Stream = v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetsData) Validate() error {
	return dara.Validate(s)
}

type CreateMediaConvertTaskRequestTargetsSegment struct {
	// The segment length, in seconds.
	//
	// example:
	//
	// 30
	Duration *float64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The media segmentation format. Valid values:
	//
	// - hls
	//
	// - dash
	//
	// example:
	//
	// hls
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
	// The start number. This parameter is supported only for hls. Default value: 0.
	//
	// example:
	//
	// 5
	StartNumber *int32 `json:"StartNumber,omitempty" xml:"StartNumber,omitempty"`
}

func (s CreateMediaConvertTaskRequestTargetsSegment) String() string {
	return dara.Prettify(s)
}

func (s CreateMediaConvertTaskRequestTargetsSegment) GoString() string {
	return s.String()
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) GetDuration() *float64 {
	return s.Duration
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) GetFormat() *string {
	return s.Format
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) GetStartNumber() *int32 {
	return s.StartNumber
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) SetDuration(v float64) *CreateMediaConvertTaskRequestTargetsSegment {
	s.Duration = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) SetFormat(v string) *CreateMediaConvertTaskRequestTargetsSegment {
	s.Format = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) SetStartNumber(v int32) *CreateMediaConvertTaskRequestTargetsSegment {
	s.StartNumber = &v
	return s
}

func (s *CreateMediaConvertTaskRequestTargetsSegment) Validate() error {
	return dara.Validate(s)
}
