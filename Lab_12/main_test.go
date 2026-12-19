package main

import "testing"

func TestNFSCloseToOpenCacheAndHDFSReplicationRecovery(t *testing.T) {
	fresh, repaired, postFail := runDFSDemo(t.TempDir())
	want := "Version-2: Updated by CLIENT_2 via NFS!"
	if fresh != want {
		t.Fatalf("expected CLIENT_1 cache invalidation to read %q, got %q", want, fresh)
	}
	if repaired == 0 {
		t.Fatalf("expected HDFS Master to re-replicate chunks after DataNode_2 failure")
	}
	if postFail != want {
		t.Fatalf("expected CLIENT_3 to read intact file after DataNode_2 crash, got %q", postFail)
	}
}
