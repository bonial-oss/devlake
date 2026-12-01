/*
Licensed to the Apache Software Foundation (ASF) under one or more
contributor license agreements.  See the NOTICE file distributed with
this work for additional information regarding copyright ownership.
The ASF licenses this file to You under the Apache License, Version 2.0
(the "License"); you may not use this file except in compliance with
the License.  You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package parser

import (
	"context"
	"testing"

	"github.com/apache/devlake/core/models/domainlayer/code"
	"github.com/apache/devlake/helpers/unithelper"
	mockdal "github.com/apache/devlake/mocks/core/dal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCommitShaSet(t *testing.T) {
	rows := []code.RepoCommit{
		{RepoId: "r1", CommitSha: "aaa"},
		{RepoId: "r1", CommitSha: "bbb"},
		{RepoId: "r1", CommitSha: "aaa"}, // duplicate is harmless
	}
	set := commitShaSet(rows)

	assert.Len(t, set, 2)
	_, hasAAA := set["aaa"]
	_, hasBBB := set["bbb"]
	_, hasCCC := set["ccc"]
	assert.True(t, hasAAA, "already-collected commit should be in the skip set")
	assert.True(t, hasBBB, "already-collected commit should be in the skip set")
	assert.False(t, hasCCC, "uncollected commit must not be skipped")
}

func TestCollectCommitsSkipsAlreadyCollected(t *testing.T) {
	repo := buildLinearRepo(t)
	repoId := "test-repo"

	dalMock := new(mockdal.Dal)
	dalMock.On("All", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		if dst, ok := args.Get(0).(*[]code.RepoCommit); ok {
			*dst = []code.RepoCommit{{RepoId: repoId, CommitSha: repo.C1}, {RepoId: repoId, CommitSha: repo.C2}}
		}
	})
	dalMock.On("All", mock.Anything, mock.Anything).Return(nil)
	ctx := unithelper.DummySubTaskContext(dalMock)
	ctx.On("GetContext").Return(context.Background())
	ctx.On("GetData").Return(&GitExtractorTaskData{Options: defaultOptions(repoId)})

	store := &recordStore{}
	require.NoError(t, newTestCollector(t, repo.Dir, repoId, store).CollectCommits(ctx))

	// C3's parent C2 was skipped but is still reachable, so C3 must not be
	// dropped by the missing-parent guard.
	assert.ElementsMatch(t, []string{repo.C3, repo.C4}, mapKeys(commitsBySha(store.commits)))
	assert.Equal(t, []string{repo.C2}, parentShas(store.parents, repo.C3))
}

func mapKeys(m map[string]*code.Commit) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func TestCommitShaSetEmpty(t *testing.T) {
	// A repo with nothing collected yet yields an empty set, so the first run
	// walks every commit (full extraction).
	set := commitShaSet(nil)
	assert.Empty(t, set)
}
