import assert from 'node:assert/strict';
import { readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { setTimeout as delay } from 'node:timers/promises';
import { pathToFileURL } from 'node:url';

const [phase, mobileRoot, origin, filename, siteId, taskId, desktopTaskId, pairingFile] = process.argv.slice(2);
const moduleURL = (file) => pathToFileURL(join(mobileRoot, 'src', file)).href;
const { connectionIdentity, normalizeConnection } = await import(moduleURL('desktop.ts'));
const { getPublishTask, getPublishWorkspace, listPublishTasks } = await import(moduleURL('publish-tasks.ts'));
const { confirmSharedPublication, getLocalPublication, migrateDraftImages, migratePublicationQueue, resumeSharedPublication } =
  await import(moduleURL('publication-queue.ts'));

const draftId = 'ef62d160-8da1-41fb-b397-8b19c246086d';
const operationId = 'f6e595ad-286c-48f6-a1d9-1e8ec0d3c9d3';
let connection;
let confirmedJPEG;
if (pairingFile) {
  const { pairDesktop, parsePairedConnection, parsePairingLink } = await import(moduleURL('remote-pairing.ts'));
  const pairedFile = pairingFile + '.receipt';
  if (phase === 'drop') {
    const { link, token, jpeg } = JSON.parse(await readFile(pairingFile, 'utf8'));
    confirmedJPEG = jpeg;
    const offer = parsePairingLink(link);
    await assert.rejects(pairDesktop(offer, token, 'Test Android'), { message: 'network' });
    connection = await pairDesktop(offer, token, 'Test Android');
    await writeFile(pairedFile, JSON.stringify(connection), { mode: 0o600 });
  } else {
    connection = parsePairedConnection(JSON.parse(await readFile(pairedFile, 'utf8')));
  }
} else {
  connection = normalizeConnection(origin, 'Planet', 'test-passcode');
}
if (phase === 'offline' || phase === 'revoked') {
  await assert.rejects(getPublishWorkspace(connection), { message: phase === 'offline' ? 'network' : 'pairing_revoked' });
  process.exit(0);
}
const workspace = await getPublishWorkspace(connection);
assert.ok(workspace);
const site = workspace.sites.find((candidate) => candidate.id === siteId);
assert.ok(site?.canPublish);
const sqlite = new DatabaseSync(filename);
const db = {
  execSync: (sql) => sqlite.exec(sql),
  getFirstSync: (sql, ...params) => sqlite.prepare(sql).get(...params) ?? null,
  runSync: (sql, ...params) => sqlite.prepare(sql).run(...params),
  withTransactionSync(work) {
    sqlite.exec('BEGIN');
    try {
      work();
      sqlite.exec('COMMIT');
    } catch (error) {
      sqlite.exec('ROLLBACK');
      throw error;
    }
  },
};

try {
  if (phase === 'drop') {
    sqlite.exec(`
      CREATE TABLE drafts (
        id TEXT PRIMARY KEY NOT NULL, title TEXT NOT NULL, content TEXT NOT NULL, updatedAt INTEGER NOT NULL,
        desktopOrigin TEXT, siteId TEXT, siteName TEXT, publishedAt INTEGER
      );
      PRAGMA user_version = 1;
    `);
    sqlite.prepare('INSERT INTO drafts (id, title, content, updatedAt) VALUES (?, ?, ?, ?)').run(
      draftId, 'Field notes', 'Original confirmed body.\n', 1,
    );
    migratePublicationQueue(db);
    migrateDraftImages?.(db);
    if (confirmedJPEG) {
      assert.equal(workspace.supportsImages, true);
      sqlite.prepare('UPDATE drafts SET imageBase64 = ? WHERE id = ?').run(confirmedJPEG, draftId);
    }
    assert.equal(confirmSharedPublication(db, draftId, {
      desktopOrigin: connectionIdentity(connection), desktopId: workspace.desktopId, siteId, siteName: site.name,
    }, operationId), true);
    await assert.rejects(resumeSharedPublication(db, connection, draftId), { message: 'network' });
    assert.equal(getLocalPublication(db, draftId).task, null);
  } else if (phase === 'replay') {
    const local = getLocalPublication(db, draftId);
    assert.equal(local.operationId, operationId);
    assert.equal(local.content, 'Original confirmed body.\n');
    if (pairingFile) assert.equal(local.imageBase64, JSON.parse(await readFile(pairingFile, 'utf8')).jpeg);
    assert.equal((await resumeSharedPublication(db, connection, draftId)).task.taskId, taskId);
    const detail = (await resumeSharedPublication(db, connection, draftId)).task;
    assert.equal(detail.taskId, taskId);
    assert.equal(detail.status, 'publishing');
  } else {
    let mobile, desktop;
    for (let attempt = 0; attempt < 50; attempt++) {
      mobile = (await resumeSharedPublication(db, connection, draftId)).task;
      desktop = await getPublishTask(connection, workspace.desktopId, desktopTaskId);
      if (mobile.status === 'completed' && desktop.status === 'completed') break;
      await delay(100);
    }
    assert.equal(mobile.taskId, taskId);
    assert.equal(mobile.status, 'completed');
    assert.equal(desktop.source, 'desktop');
    assert.equal(desktop.status, 'completed');
    const recent = await listPublishTasks(connection, workspace.desktopId);
    assert.deepEqual(recent.map((task) => task.taskId).sort(), [taskId, desktopTaskId].sort());
  }
} finally {
  sqlite.close();
}
