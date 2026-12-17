package dhtcrawler

import (
	"testing"

	anacrolixmetainfo "github.com/anacrolix/torrent/metainfo"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/metainfo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTorrentModelSkipsDuplicateFilePaths(t *testing.T) {
	t.Parallel()

	info := metainfo.Info{
		Name: "test",
		Files: []anacrolixmetainfo.FileInfo{
			{Path: []string{"a.txt"}, Length: 1},
			{Path: []string{"a.txt"}, Length: 2},
			{Path: []string{"b.txt"}, Length: 3},
		},
	}

	torrent, err := createTorrentModel(protocol.ID{}, info, false, 100)
	require.NoError(t, err)
	require.Len(t, torrent.Files, 2)

	assert.Equal(t, "a.txt", torrent.Files[0].Path)
	assert.Equal(t, uint(0), torrent.Files[0].Index)
	assert.Equal(t, "b.txt", torrent.Files[1].Path)
	assert.Equal(t, uint(2), torrent.Files[1].Index)
}

func TestCreateTorrentModelSkipsPaddingFiles(t *testing.T) {
	t.Parallel()

	info := metainfo.Info{
		Name: "test",
		Files: []anacrolixmetainfo.FileInfo{
			{Path: []string{"a.mkv"}, Length: 10},
			{
				Path:              []string{"attr-padding.bin"},
				Length:            20,
				ExtendedFileAttrs: anacrolixmetainfo.ExtendedFileAttrs{Attr: "p"},
			},
			{Path: []string{".pad", "30"}, Length: 30},
			{Path: []string{"_____padding_file_0_if you see this file, please update to BitComet 0.85 or above____"}, Length: 5},
			{Path: []string{"b", "c.mkv"}, Length: 40},
		},
	}

	torrent, err := createTorrentModel(protocol.ID{}, info, false, 100)
	require.NoError(t, err)

	require.Len(t, torrent.Files, 2)
	assert.Equal(t, uint(0), torrent.Files[0].Index)
	assert.Equal(t, uint(4), torrent.Files[1].Index)
	assert.Equal(t, model.NewNullUint(2), torrent.FilesCount)
	assert.Equal(t, model.FilesStatusMulti, torrent.FilesStatus)
}

func TestCreateTorrentModelKeepsPadDirectoryContentFiles(t *testing.T) {
	t.Parallel()

	// A file in a directory named .pad whose name isn't its length isn't padding.
	info := metainfo.Info{
		Name: "test",
		Files: []anacrolixmetainfo.FileInfo{
			{Path: []string{".pad", "notes.txt"}, Length: 10},
			{Path: []string{"a.mkv"}, Length: 20},
		},
	}

	torrent, err := createTorrentModel(protocol.ID{}, info, false, 100)
	require.NoError(t, err)
	assert.Len(t, torrent.Files, 2)
}

func TestCreateTorrentModelThresholdCountsOnlyContentFiles(t *testing.T) {
	t.Parallel()

	info := metainfo.Info{
		Name: "test",
		Files: []anacrolixmetainfo.FileInfo{
			{Path: []string{"a.mkv"}, Length: 10},
			{Path: []string{".pad", "6"}, Length: 6},
			{Path: []string{"b.mkv"}, Length: 20},
			{Path: []string{".pad", "12"}, Length: 12},
			{Path: []string{"c.mkv"}, Length: 30},
		},
	}

	torrent, err := createTorrentModel(protocol.ID{}, info, false, 3)
	require.NoError(t, err)
	assert.Equal(t, model.FilesStatusMulti, torrent.FilesStatus)
	assert.Len(t, torrent.Files, 3)

	torrent, err = createTorrentModel(protocol.ID{}, info, false, 2)
	require.NoError(t, err)
	assert.Equal(t, model.FilesStatusOverThreshold, torrent.FilesStatus)
	assert.Equal(t, model.NewNullUint(3), torrent.FilesCount)
	require.Len(t, torrent.Files, 2)
	assert.Equal(t, uint(2), torrent.Files[1].Index)
}
