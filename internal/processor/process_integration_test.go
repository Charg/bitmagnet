package processor

import (
	"context"
	"database/sql/driver"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/blocking"
	"github.com/bitmagnet-io/bitmagnet/internal/classifier"
	"github.com/bitmagnet-io/bitmagnet/internal/classifier/classification"
	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/database/postgrestest"
	"github.com/bitmagnet-io/bitmagnet/internal/database/search"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRunner classifies every torrent as a movie, except those it is told to delete.
type fakeRunner struct {
	deletes map[protocol.ID]struct{}
}

func (r fakeRunner) Run(
	_ context.Context, _ string, _ classifier.Flags, t model.Torrent,
) (classification.Result, error) {
	if _, ok := r.deletes[t.InfoHash]; ok {
		return classification.Result{}, classification.ErrDeleteTorrent
	}

	return classification.Result{
		ContentAttributes: classification.ContentAttributes{
			ContentType: model.NewNullContentType(model.ContentTypeMovie),
		},
	}, nil
}

type fakeBlockingManager struct {
	blocking.Manager
}

func (fakeBlockingManager) Block(context.Context, []protocol.ID, bool) error {
	return nil
}

func newTestProcessor(t *testing.T, q *dao.Query, runner classifier.Runner) processor {
	t.Helper()

	s, err := search.New(search.Params{
		Query: lazy.New(func() (*dao.Query, error) { return q, nil }),
	}).Search.Get()
	require.NoError(t, err)

	return processor{
		search:          s,
		runner:          runner,
		dao:             q,
		blockingManager: fakeBlockingManager{},
	}
}

func createTestTorrent(t *testing.T, q *dao.Query) protocol.ID {
	t.Helper()

	infoHash := protocol.RandomNodeID()

	require.NoError(t, q.Torrent.WithContext(context.Background()).Create(&model.Torrent{
		InfoHash:    infoHash,
		Name:        "Some Movie 2020 1080p",
		FilesStatus: model.FilesStatusSingle,
	}))

	t.Cleanup(func() {
		_, _ = q.Torrent.WithContext(context.Background()).Where(
			q.Torrent.InfoHash.In(driver.Valuer(infoHash)),
		).Delete()
	})

	return infoHash
}

func countQueuedJobsFor(t *testing.T, q *dao.Query, infoHash protocol.ID) int64 {
	t.Helper()

	var n int64

	require.NoError(t, q.QueueJob.WithContext(context.Background()).UnderlyingDB().Raw(
		"SELECT count(*) FROM queue_jobs WHERE queue = ? AND payload::text LIKE ?", MessageName, "%"+infoHash.String()+"%",
	).Row().Scan(&n))

	return n
}

// TestProcessSkipsMissingInfoHashes checks that torrents deleted after a job was queued don't fail the job or get
// queued again, as retrying them can never succeed.
func TestProcessSkipsMissingInfoHashes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	q := postgrestest.Open(t)
	p := newTestProcessor(t, q, fakeRunner{})

	missing := protocol.RandomNodeID()

	require.NoError(t, p.Process(ctx, MessageParams{InfoHashes: []protocol.ID{missing}}))

	present := createTestTorrent(t, q)

	require.NoError(t, p.Process(ctx, MessageParams{InfoHashes: []protocol.ID{present, missing}}))

	assert.Zero(t, countQueuedJobsFor(t, q, missing))

	stored, err := q.TorrentContent.WithContext(ctx).Where(q.TorrentContent.InfoHash.Eq(present)).First()
	require.NoError(t, err)
	assert.Equal(t, model.NewNullContentType(model.ContentTypeMovie), stored.ContentType)
}

// TestProcessDeletesWhenClassifierDeletesAll checks that a batch whose torrents the classifier all deletes still
// persists the deletions.
func TestProcessDeletesWhenClassifierDeletesAll(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	q := postgrestest.Open(t)

	infoHash := createTestTorrent(t, q)
	p := newTestProcessor(t, q, fakeRunner{deletes: map[protocol.ID]struct{}{infoHash: {}}})

	require.NoError(t, p.Process(ctx, MessageParams{InfoHashes: []protocol.ID{infoHash}}))

	n, err := q.Torrent.WithContext(ctx).Where(q.Torrent.InfoHash.Eq(infoHash)).Count()
	require.NoError(t, err)
	assert.Zero(t, n)
}
