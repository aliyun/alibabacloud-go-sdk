// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInputFile interface {
	dara.Model
	String() string
	GoString() string
	SetAddresses(v []*Address) *InputFile
	GetAddresses() []*Address
	SetAlbum(v string) *InputFile
	GetAlbum() *string
	SetAlbumArtist(v string) *InputFile
	GetAlbumArtist() *string
	SetArtist(v string) *InputFile
	GetArtist() *string
	SetComposer(v string) *InputFile
	GetComposer() *string
	SetContentType(v string) *InputFile
	GetContentType() *string
	SetCustomId(v string) *InputFile
	GetCustomId() *string
	SetCustomLabels(v map[string]interface{}) *InputFile
	GetCustomLabels() map[string]interface{}
	SetFigures(v []*InputFileFigures) *InputFile
	GetFigures() []*InputFileFigures
	SetFileHash(v string) *InputFile
	GetFileHash() *string
	SetLabels(v []*Label) *InputFile
	GetLabels() []*Label
	SetLatLong(v string) *InputFile
	GetLatLong() *string
	SetMediaType(v string) *InputFile
	GetMediaType() *string
	SetOSSURI(v string) *InputFile
	GetOSSURI() *string
	SetPerformer(v string) *InputFile
	GetPerformer() *string
	SetProduceTime(v string) *InputFile
	GetProduceTime() *string
	SetTitle(v string) *InputFile
	GetTitle() *string
	SetURI(v string) *InputFile
	GetURI() *string
}

type InputFile struct {
	// The list of address information.
	//
	// 	Notice: This field takes effect only for the UpdateFileMeta and BatchUpdateFileMeta operations.</notice>
	Addresses []*Address `json:"Addresses,omitempty" xml:"Addresses,omitempty" type:"Repeated"`
	// The album.
	//
	// example:
	//
	// FirstAlbum
	Album *string `json:"Album,omitempty" xml:"Album,omitempty"`
	// The album artist.
	//
	// example:
	//
	// Jane
	AlbumArtist *string `json:"AlbumArtist,omitempty" xml:"AlbumArtist,omitempty"`
	// The artist.
	//
	// example:
	//
	// Jane
	Artist *string `json:"Artist,omitempty" xml:"Artist,omitempty"`
	// The composer.
	//
	// example:
	//
	// Jane
	Composer *string `json:"Composer,omitempty" xml:"Composer,omitempty"`
	// Optional. Leave this field empty in most cases. The content type (MIME type) of the file.
	//
	// example:
	//
	// image/jpeg
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// Optional. The custom ID of the file. After the file is indexed into the dataset, this ID is stored as an attribute of the row metadata to associate and map the file with your business system. You can specify this value based on your business requirements, such as associating a URI with an ID in your system. Specify a globally unique value.
	//
	// During queries, this field supports prefix queries and sorting. For more information, see [Supported fields and operators](https://help.aliyun.com/document_detail/2743991.html).
	//
	// example:
	//
	// member-image-id-0001
	CustomId *string `json:"CustomId,omitempty" xml:"CustomId,omitempty"`
	// Optional. The list of custom labels for the file. This field stores custom key names and key-value pairs for your business. You can use these labels as filters during queries. For more information, see [Supported fields and operators](https://help.aliyun.com/document_detail/2743991.html).
	//
	// example:
	//
	// {
	//
	//       "MemberName": "Tim",
	//
	//       "Enabled": "True",
	//
	//       "ItemCount": "10"
	//
	// }
	CustomLabels map[string]interface{} `json:"CustomLabels,omitempty" xml:"CustomLabels,omitempty"`
	// Optional. The list of figures to be updated. This field is used to remove a figure from a figure group or modify a figure group. For more information, see [Face clustering](https://help.aliyun.com/document_detail/477175.html).
	//
	// 	Notice: This field takes effect only for the UpdateFileMeta and BatchUpdateFileMeta operations.</notice>
	Figures []*InputFileFigures `json:"Figures,omitempty" xml:"Figures,omitempty" type:"Repeated"`
	// Optional. Leave this field empty in most cases. The hash value of the file. This field is required only when the URI is a PDS URI.
	//
	// example:
	//
	// 1d9c280a7c4f67f7ef873e28449dbe17
	FileHash *string `json:"FileHash,omitempty" xml:"FileHash,omitempty"`
	// The list of intelligent labels.
	//
	// 	Notice: This field takes effect only for the UpdateFileMeta and BatchUpdateFileMeta operations.</notice>
	Labels []*Label `json:"Labels,omitempty" xml:"Labels,omitempty" type:"Repeated"`
	// The GPS latitude and longitude information.
	//
	// example:
	//
	// 30.134390,120.074997
	LatLong *string `json:"LatLong,omitempty" xml:"LatLong,omitempty"`
	// Optional. Leave this field empty in most cases. The media type of the file.
	//
	// example:
	//
	// image
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// Optional. Leave this field empty in most cases. The path of the OSS file. This field is optional only when the URI is a PDS URI.
	//
	// example:
	//
	// oss://test-bucket/test-object.jpg
	OSSURI *string `json:"OSSURI,omitempty" xml:"OSSURI,omitempty"`
	// The performer.
	//
	// example:
	//
	// Jane
	Performer *string `json:"Performer,omitempty" xml:"Performer,omitempty"`
	// The time when the photo was taken.
	//
	// example:
	//
	// 2021-06-29T14:50:13.011643661+08:00
	ProduceTime *string `json:"ProduceTime,omitempty" xml:"ProduceTime,omitempty"`
	// The title of the file.
	//
	// example:
	//
	// test
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// Required. The URI of the file object to be indexed or whose metadata is to be updated in the current request. OSS and PDS URIs are supported.
	//
	// The format of an OSS URI is `oss://${Bucket}/${Object}`, where `${Bucket}` is the name of the OSS bucket that resides in the same region as the current project, and `${Object}` is the full path of the file including the file name extension.
	//
	// The format of a PDS URI is `pds://domains/${domain}/drives/${drive}/files/${file}/revisions/${revision}`.
	//
	// 	Notice: URIs that start with `HTTP` are not supported.</notice>
	//
	// example:
	//
	// oss://test-bucket/test-object
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s InputFile) String() string {
	return dara.Prettify(s)
}

func (s InputFile) GoString() string {
	return s.String()
}

func (s *InputFile) GetAddresses() []*Address {
	return s.Addresses
}

func (s *InputFile) GetAlbum() *string {
	return s.Album
}

func (s *InputFile) GetAlbumArtist() *string {
	return s.AlbumArtist
}

func (s *InputFile) GetArtist() *string {
	return s.Artist
}

func (s *InputFile) GetComposer() *string {
	return s.Composer
}

func (s *InputFile) GetContentType() *string {
	return s.ContentType
}

func (s *InputFile) GetCustomId() *string {
	return s.CustomId
}

func (s *InputFile) GetCustomLabels() map[string]interface{} {
	return s.CustomLabels
}

func (s *InputFile) GetFigures() []*InputFileFigures {
	return s.Figures
}

func (s *InputFile) GetFileHash() *string {
	return s.FileHash
}

func (s *InputFile) GetLabels() []*Label {
	return s.Labels
}

func (s *InputFile) GetLatLong() *string {
	return s.LatLong
}

func (s *InputFile) GetMediaType() *string {
	return s.MediaType
}

func (s *InputFile) GetOSSURI() *string {
	return s.OSSURI
}

func (s *InputFile) GetPerformer() *string {
	return s.Performer
}

func (s *InputFile) GetProduceTime() *string {
	return s.ProduceTime
}

func (s *InputFile) GetTitle() *string {
	return s.Title
}

func (s *InputFile) GetURI() *string {
	return s.URI
}

func (s *InputFile) SetAddresses(v []*Address) *InputFile {
	s.Addresses = v
	return s
}

func (s *InputFile) SetAlbum(v string) *InputFile {
	s.Album = &v
	return s
}

func (s *InputFile) SetAlbumArtist(v string) *InputFile {
	s.AlbumArtist = &v
	return s
}

func (s *InputFile) SetArtist(v string) *InputFile {
	s.Artist = &v
	return s
}

func (s *InputFile) SetComposer(v string) *InputFile {
	s.Composer = &v
	return s
}

func (s *InputFile) SetContentType(v string) *InputFile {
	s.ContentType = &v
	return s
}

func (s *InputFile) SetCustomId(v string) *InputFile {
	s.CustomId = &v
	return s
}

func (s *InputFile) SetCustomLabels(v map[string]interface{}) *InputFile {
	s.CustomLabels = v
	return s
}

func (s *InputFile) SetFigures(v []*InputFileFigures) *InputFile {
	s.Figures = v
	return s
}

func (s *InputFile) SetFileHash(v string) *InputFile {
	s.FileHash = &v
	return s
}

func (s *InputFile) SetLabels(v []*Label) *InputFile {
	s.Labels = v
	return s
}

func (s *InputFile) SetLatLong(v string) *InputFile {
	s.LatLong = &v
	return s
}

func (s *InputFile) SetMediaType(v string) *InputFile {
	s.MediaType = &v
	return s
}

func (s *InputFile) SetOSSURI(v string) *InputFile {
	s.OSSURI = &v
	return s
}

func (s *InputFile) SetPerformer(v string) *InputFile {
	s.Performer = &v
	return s
}

func (s *InputFile) SetProduceTime(v string) *InputFile {
	s.ProduceTime = &v
	return s
}

func (s *InputFile) SetTitle(v string) *InputFile {
	s.Title = &v
	return s
}

func (s *InputFile) SetURI(v string) *InputFile {
	s.URI = &v
	return s
}

func (s *InputFile) Validate() error {
	if s.Addresses != nil {
		for _, item := range s.Addresses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Figures != nil {
		for _, item := range s.Figures {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InputFileFigures struct {
	// The ID of the figure cluster. This includes the following reserved special cluster ID names:
	//
	// - figure-cluster-id-independent: The face does not have a suitable group at the moment. When new images are added to the dataset and face clustering is performed, this face may be assigned to a group.
	//
	// - figure-cluster-id-unavailable: The face has not been clustered yet. That is, face clustering has not been performed after new images are added to the dataset.
	//
	// example:
	//
	// Cluster-dbe72fec-b84c-4ab6-885b-3678e64****
	FigureClusterId *string `json:"FigureClusterId,omitempty" xml:"FigureClusterId,omitempty"`
	// The ID of the figure object.
	//
	// example:
	//
	// 2cb3c51e-b406-4b0c-af1b-897d88e1****
	FigureId *string `json:"FigureId,omitempty" xml:"FigureId,omitempty"`
	// The figure type. Set this field to the fixed value `face`.
	//
	// example:
	//
	// face
	FigureType *string `json:"FigureType,omitempty" xml:"FigureType,omitempty"`
}

func (s InputFileFigures) String() string {
	return dara.Prettify(s)
}

func (s InputFileFigures) GoString() string {
	return s.String()
}

func (s *InputFileFigures) GetFigureClusterId() *string {
	return s.FigureClusterId
}

func (s *InputFileFigures) GetFigureId() *string {
	return s.FigureId
}

func (s *InputFileFigures) GetFigureType() *string {
	return s.FigureType
}

func (s *InputFileFigures) SetFigureClusterId(v string) *InputFileFigures {
	s.FigureClusterId = &v
	return s
}

func (s *InputFileFigures) SetFigureId(v string) *InputFileFigures {
	s.FigureId = &v
	return s
}

func (s *InputFileFigures) SetFigureType(v string) *InputFileFigures {
	s.FigureType = &v
	return s
}

func (s *InputFileFigures) Validate() error {
	return dara.Validate(s)
}
