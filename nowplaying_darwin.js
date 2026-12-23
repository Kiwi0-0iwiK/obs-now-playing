ObjC.import('Foundation');

function run() {
  const out = [];
  // Spotify 和「音樂」可以直接問，所以兩個同時開著也都看得到。
  for (const id of ['com.spotify.client', 'com.apple.Music']) {
    try {
      const a = Application(id);
      if (!a.running()) continue;
      const st = String(a.playerState());
      if (st === 'stopped') continue;
      const t = a.currentTrack, sp = id === 'com.spotify.client';
      out.push({
        id, name: '', title: t.name() || '', artist: t.artist() || '', album: t.album() || '',
        playing: st === 'playing', pos: a.playerPosition() || 0,
        dur: (t.duration() || 0) / (sp ? 1000 : 1), art: sp ? (t.artworkUrl() || '') : ''
      });
    } catch (e) { /* 沒安裝或使用者沒允許控制 */ }
  }
  // 其他程式（瀏覽器等）用系統的「正在播放」，macOS 一次只給一個。
  try {
    $.NSBundle.bundleWithPath('/System/Library/PrivateFrameworks/MediaRemote.framework/').load;
    const R = $.NSClassFromString('MRNowPlayingRequest');
    const c = R.localNowPlayingPlayerPath.client, item = R.localNowPlayingItem;
    const str = v => { const s = ObjC.unwrap(v); return typeof s === 'string' ? s : ''; };
    let id = '';
    try { id = str(c.parentApplicationBundleIdentifier); } catch (e) {}
    id = id || str(c.bundleIdentifier);
    const info = item.nowPlayingInfo;
    const get = k => ObjC.unwrap(info.valueForKey('kMRMediaRemoteNowPlayingInfo' + k));
    if (id && !out.some(o => o.id === id)) {
      let pos = Number(get('ElapsedTime')) || 0;
      try { pos = Number(item.metadata.calculatedPlaybackPosition) || pos; } catch (e) {}
      out.push({
        id, name: str(c.displayName), title: get('Title') || '', artist: get('Artist') || '', album: get('Album') || '',
        playing: Number(get('PlaybackRate')) > 0, pos, dur: Number(get('Duration')) || 0, art: ''
      });
    }
  } catch (e) { /* 目前沒有任何程式在播放 */ }
  return JSON.stringify(out);
}
