// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVodPackagingConfig interface {
	dara.Model
	String() string
	GoString() string
	SetDrmProvider(v *VodPackagingConfigDrmProvider) *VodPackagingConfig
	GetDrmProvider() *VodPackagingConfigDrmProvider
	SetManifestName(v string) *VodPackagingConfig
	GetManifestName() *string
	SetSegmentDuration(v int64) *VodPackagingConfig
	GetSegmentDuration() *int64
	SetStreamSelection(v *VodPackagingConfigStreamSelection) *VodPackagingConfig
	GetStreamSelection() *VodPackagingConfigStreamSelection
}

type VodPackagingConfig struct {
	// The DRM encryption provider configuration.
	DrmProvider *VodPackagingConfigDrmProvider `json:"DrmProvider,omitempty" xml:"DrmProvider,omitempty" type:"Struct"`
	// The manifest name. The value must match the regular expression [A-Za-z0-9_]+ and be up to 128 characters in length.
	//
	// example:
	//
	// index
	ManifestName *string `json:"ManifestName,omitempty" xml:"ManifestName,omitempty"`
	// The duration of each segment, in seconds. The actual segment duration is rounded to the nearest multiple of the source segment duration. Valid values: 1 to 30.
	//
	// example:
	//
	// 6
	SegmentDuration *int64 `json:"SegmentDuration,omitempty" xml:"SegmentDuration,omitempty"`
	// The packaging output stream selection configuration.
	StreamSelection *VodPackagingConfigStreamSelection `json:"StreamSelection,omitempty" xml:"StreamSelection,omitempty" type:"Struct"`
}

func (s VodPackagingConfig) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingConfig) GoString() string {
	return s.String()
}

func (s *VodPackagingConfig) GetDrmProvider() *VodPackagingConfigDrmProvider {
	return s.DrmProvider
}

func (s *VodPackagingConfig) GetManifestName() *string {
	return s.ManifestName
}

func (s *VodPackagingConfig) GetSegmentDuration() *int64 {
	return s.SegmentDuration
}

func (s *VodPackagingConfig) GetStreamSelection() *VodPackagingConfigStreamSelection {
	return s.StreamSelection
}

func (s *VodPackagingConfig) SetDrmProvider(v *VodPackagingConfigDrmProvider) *VodPackagingConfig {
	s.DrmProvider = v
	return s
}

func (s *VodPackagingConfig) SetManifestName(v string) *VodPackagingConfig {
	s.ManifestName = &v
	return s
}

func (s *VodPackagingConfig) SetSegmentDuration(v int64) *VodPackagingConfig {
	s.SegmentDuration = &v
	return s
}

func (s *VodPackagingConfig) SetStreamSelection(v *VodPackagingConfigStreamSelection) *VodPackagingConfig {
	s.StreamSelection = v
	return s
}

func (s *VodPackagingConfig) Validate() error {
	if s.DrmProvider != nil {
		if err := s.DrmProvider.Validate(); err != nil {
			return err
		}
	}
	if s.StreamSelection != nil {
		if err := s.StreamSelection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VodPackagingConfigDrmProvider struct {
	// The encryption algorithm. Valid values:
	//
	// - AES_128
	//
	// - SAMPLE_AES
	//
	// example:
	//
	// AES_128
	EncryptionMethod *string `json:"EncryptionMethod,omitempty" xml:"EncryptionMethod,omitempty"`
	// The optional 128-bit (16-byte) hexadecimal value, represented by a 32-character string, used with the key for encrypted data blocks. If you do not specify this value, MediaPackage creates a constant initialization vector (IV). Default value: empty. If specified, the value is passed through to the provider as a constant initialization vector.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	IV *string `json:"IV,omitempty" xml:"IV,omitempty"`
	// The DRM system IDs. The number of system IDs is determined by the protocol type used:
	//
	// - DASH: up to two.
	//
	// - HLS: one.
	//
	// - HLS_CMAF: up to two.
	//
	// Only Apple FairPlay, Google Widevine, and Microsoft PlayReady DRM systems are supported. The corresponding SystemIds are:
	//
	// Apple FairPlay:
	//
	// 94ce86fb-07ff-4f43-adb8-93d2fa968ca2
	//
	// Google Widevine:
	//
	// edef8ba9-79d6-4ace-a3c8-27dcd51d21ed
	//
	// Microsoft PlayReady:
	//
	// 9a04f079-9840-4286-ab92-e65be0885f95.
	SystemIds []*string `json:"SystemIds,omitempty" xml:"SystemIds,omitempty" type:"Repeated"`
	// The service URL of the DRM key provider. Specify this parameter based on the provider\"s integration plan when configuring DRM encryption.
	//
	// example:
	//
	// https://drm.example.com/getcontent
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s VodPackagingConfigDrmProvider) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingConfigDrmProvider) GoString() string {
	return s.String()
}

func (s *VodPackagingConfigDrmProvider) GetEncryptionMethod() *string {
	return s.EncryptionMethod
}

func (s *VodPackagingConfigDrmProvider) GetIV() *string {
	return s.IV
}

func (s *VodPackagingConfigDrmProvider) GetSystemIds() []*string {
	return s.SystemIds
}

func (s *VodPackagingConfigDrmProvider) GetUrl() *string {
	return s.Url
}

func (s *VodPackagingConfigDrmProvider) SetEncryptionMethod(v string) *VodPackagingConfigDrmProvider {
	s.EncryptionMethod = &v
	return s
}

func (s *VodPackagingConfigDrmProvider) SetIV(v string) *VodPackagingConfigDrmProvider {
	s.IV = &v
	return s
}

func (s *VodPackagingConfigDrmProvider) SetSystemIds(v []*string) *VodPackagingConfigDrmProvider {
	s.SystemIds = v
	return s
}

func (s *VodPackagingConfigDrmProvider) SetUrl(v string) *VodPackagingConfigDrmProvider {
	s.Url = &v
	return s
}

func (s *VodPackagingConfigDrmProvider) Validate() error {
	return dara.Validate(s)
}

type VodPackagingConfigStreamSelection struct {
	// The maximum video stream bitrate, in bps.
	//
	// example:
	//
	// 1000000000
	MaxVideoBitsPerSecond *int64 `json:"MaxVideoBitsPerSecond,omitempty" xml:"MaxVideoBitsPerSecond,omitempty"`
	// The minimum video stream bitrate, in bps.
	//
	// example:
	//
	// 100000
	MinVideoBitsPerSecond *int64 `json:"MinVideoBitsPerSecond,omitempty" xml:"MinVideoBitsPerSecond,omitempty"`
	// The stream sorting rules. Valid values:
	//
	// - ORIGINAL: Keeps the input ordinal numbers.
	//
	// - VIDEO_BITRATE_ASCENDING: Sorts by video stream bitrate in ascending order.
	//
	// - VIDEO_BITRATE_DESCENDING: Sorts by video stream bitrate in descending order.
	//
	// example:
	//
	// ORIGINAL
	StreamOrder *string `json:"StreamOrder,omitempty" xml:"StreamOrder,omitempty"`
}

func (s VodPackagingConfigStreamSelection) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingConfigStreamSelection) GoString() string {
	return s.String()
}

func (s *VodPackagingConfigStreamSelection) GetMaxVideoBitsPerSecond() *int64 {
	return s.MaxVideoBitsPerSecond
}

func (s *VodPackagingConfigStreamSelection) GetMinVideoBitsPerSecond() *int64 {
	return s.MinVideoBitsPerSecond
}

func (s *VodPackagingConfigStreamSelection) GetStreamOrder() *string {
	return s.StreamOrder
}

func (s *VodPackagingConfigStreamSelection) SetMaxVideoBitsPerSecond(v int64) *VodPackagingConfigStreamSelection {
	s.MaxVideoBitsPerSecond = &v
	return s
}

func (s *VodPackagingConfigStreamSelection) SetMinVideoBitsPerSecond(v int64) *VodPackagingConfigStreamSelection {
	s.MinVideoBitsPerSecond = &v
	return s
}

func (s *VodPackagingConfigStreamSelection) SetStreamOrder(v string) *VodPackagingConfigStreamSelection {
	s.StreamOrder = &v
	return s
}

func (s *VodPackagingConfigStreamSelection) Validate() error {
	return dara.Validate(s)
}
