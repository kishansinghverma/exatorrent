import { writable, get } from 'svelte/store';
import type { Writable } from 'svelte/store';
import slocation from 'slocation';
import { toast } from 'svelte-sonner';

export const minPasswordLength = 6;
export const isPasswordLengthValid = (password: string) => Array.from(password).length >= minPasswordLength;

export interface DlObject {
  infohash: string;
  name?: string;
  bytescompleted?: number;
  bytesread?: number;
  downloadrate?: number;
  bytesmissing?: number;
  length?: number;
  state: string;
  queued?: boolean;
  seeding?: boolean;
}

export interface SyncJob {
  key: string;
  infohash: string;
  path: string;
  filename: string;
  state: string;
  bytessent: number;
  totalbytes: number;
  speedbps: number;
  partsdone: number;
  totalparts: number;
  error?: string;
  updatedat: number;
}

interface RespObject {
  type: string;
  state: string;
  infohash?: string;
  message: string;
}

interface FsFile {
  name: string;
  path: string;
  size: number;
  isdir: boolean;
}

interface TorrentFile {
  bytescompleted: number;
  displaypath: string;
  length: number;
  offset: number;
  path: string;
  priority: number;
}

interface DevInfo {
  arch: string;
  numbercpu: number;
  cpumodel: string;
  hostname: string;
  platform: string;
  os: string;
  totalmem: number;
  goversion: string;
  startedat: string;
}

interface DevStats {
  cpucycles: number;
  diskfree: number;
  diskpercent: number;
  mempercent: number;
  gomem: number;
  gomemsys: number;
  goroutines: number;
}

interface TorrentStats {
  TotalPeers: number;
  PendingPeers: number;
  ActivePeers: number;
  ConnectedSeeders: number;
  HalfOpenPeers: number;
  BytesWritten: number;
  BytesWrittenData: number;
  BytesRead: number;
  BytesReadData: number;
  BytesReadUsefulData: number;
  ChunksWritten: number;
  ChunksRead: number;
  ChunksReadUseful: number;
  ChunksReadWasted: number;
  MetadataChunksRead: number;
  PiecesDirtiedGood: number;
  PiecesDirtiedBad: number;
}

interface UserConn {
  username: string;
  isadmin: boolean;
  contime: string;
}

interface Userrepr {
  Username: string;
  Token: string;
  UserType: number;
  CreatedAt: string;
}

interface TorcSettings {
  TUploadRateLimiter: number;
  TDownloadRateLimiter: number;
  DisableLocalCache: boolean;
  OnlineCacheURL: string;
  TrackerRefresh: number;
  TrackerListURLs: string[];
  DisAllowTrackersUser: boolean;
  DisAllowTrackersCache: boolean;
  GlobalSeedRatio: number;
  SRRefresh: number;
  DontRemoveCacheInfo: boolean;
  maxactivedownloads?: number;
}

interface DiskStats {
  total: number;
  free: number;
  used: number;
  usedPercent: number;
}

export let socket: WebSocket | undefined;
export const isSignedIn = writable(false);
export const manuallyDisconnected = writable(localStorage.getItem('exadisconnected') === 'true');
export const isDisConnected = writable(get(manuallyDisconnected));
export const dontstart = writable(localStorage.getItem('dontstart') === 'true' ? 'true' : 'false');
export const isAdmin = writable(false);
export const downloadslist: Writable<{ has: boolean; data: DlObject[] }> = writable({
  has: false,
  data: []
});
export const syncjobs: Writable<Record<string, SyncJob>> = writable({});
export const torrentinfo: Writable<DlObject> = writable({} as DlObject);
export const istrntlocked: Writable<boolean> = writable(false);
export const resplist: Writable<{ has: boolean; data: RespObject[] }> = writable({
  has: false,
  data: []
});

export const torrentstats: Writable<TorrentStats> = writable({} as TorrentStats);

export const torcstatus: Writable<Object> = writable({});
export const machinfo: Writable<DevInfo> = writable({} as DevInfo);
export const machstats: Writable<DevStats> = writable({} as DevStats);

export const fsdirinfo: Writable<FsFile[]> = writable([]);
export const torrentfiles: Writable<TorrentFile[]> = writable([]);

export const fileviewpath: Writable<string> = writable('');
export const fileviewinfohash: Writable<string> = writable('');

export const fsfileinfo: Writable<FsFile> = writable({} as FsFile);
export const torrentfileinfo: Writable<TorrentFile> = writable({} as TorrentFile);
export const adminmode: Writable<boolean> = writable(false);

export const usersfortorrent: Writable<string[]> = writable([] as string[]);
export const torrentsforuser: Writable<string[]> = writable([] as string[]);

export const userconnlist: Writable<UserConn[]> = writable([] as UserConn[]);
export const userlist: Writable<Userrepr[]> = writable([] as Userrepr[]);
export const engconfig: Writable<TorcSettings> = writable({} as TorcSettings);

export const torctime: Writable<{ addedat: string; startedat: string }> = writable({ addedat: '', startedat: '' });

export const diskstats: Writable<DiskStats> = writable({} as DiskStats);

export const nooftrackersintrackerdb: Writable<number> = writable(0);

export const hasMachinfo: Writable<boolean> = writable(false);

export const terrormsg: Writable<{ has: boolean; msg: string }> = writable({ has: true, msg: '' });
export const versionstr: Writable<string> = writable('');
export const versionchecked: Writable<boolean> = writable(false);

export const encodePathSegments = (filePath: string) => filePath.split('/').map(encodeURIComponent).join('/');

let un = '';
let pw = '';
let connecting = false;
let connectionAttempt = 0;
const torrentRateSamples = new Map<string, { bytes: number; at: number; rate?: number }>();

const addDownloadRates = (torrents: DlObject[]) => {
  const now = performance.now();
  const currentHashes = new Set(torrents.map((torrent) => torrent.infohash));
  for (const hash of torrentRateSamples.keys()) {
    if (!currentHashes.has(hash)) torrentRateSamples.delete(hash);
  }

  return torrents.map((torrent) => {
    const bytes = torrent.bytesread ?? 0;
    const previous = torrentRateSamples.get(torrent.infohash);
    const elapsed = previous ? now - previous.at : 0;
    if (previous && elapsed < 1500) return { ...torrent, downloadrate: previous.rate };

    const rate = previous && bytes >= previous.bytes ? ((bytes - previous.bytes) * 1000) / elapsed : 0;
    torrentRateSamples.set(torrent.infohash, { bytes, at: now, rate });
    return { ...torrent, downloadrate: previous ? rate : undefined };
  });
};

const clearConnectionData = () => {
  torrentRateSamples.clear();
  downloadslist.set({ has: false, data: [] });
  syncjobs.set({});
  torrentinfo.set({} as DlObject);
  istrntlocked.set(false);
  resplist.set({ has: false, data: [] });
  torrentstats.set({} as TorrentStats);
  torcstatus.set({});
  machinfo.set({} as DevInfo);
  machstats.set({} as DevStats);
  fsdirinfo.set([]);
  torrentfiles.set([]);
  torrentfileinfo.set({} as TorrentFile);
  usersfortorrent.set([]);
  torrentsforuser.set([]);
  userconnlist.set([]);
  userlist.set([]);
  engconfig.set({} as TorcSettings);
  torctime.set({ addedat: '', startedat: '' });
  diskstats.set({} as DiskStats);
  hasMachinfo.set(false);
  nooftrackersintrackerdb.set(0);
  terrormsg.set({ has: true, msg: 'Disconnected' });

  if (window.location.pathname !== '/file') {
    fileviewpath.set('');
    fileviewinfohash.set('');
    fsfileinfo.set({} as FsFile);
  }
};

const markDisconnected = () => {
  isSignedIn.set(false);
  isDisConnected.set(true);
  isAdmin.set(false);
  adminmode.set(false);
  clearConnectionData();
};

const openSocket = () => {
  const ws = new WebSocket((window.location.protocol === 'https:' ? 'wss://' : 'ws://') + window.location.host + '/api/socket');
  socket = ws;
  ws.onopen = () => {
    if (socket !== ws) return;
    connecting = false;
    isSignedIn.set(true);
    isDisConnected.set(false);
    isAdmin.set(localStorage.getItem('exausertype') === 'admin');
    adminmode.set(false);
    if (window.location.pathname === '/signin') {
      slocation.goto('/');
    }
  };
  ws.onmessage = (event) => {
    if (socket === ws) SocketHandler(event);
  };
  ws.onclose = () => {
    if (socket !== ws) return;
    connecting = false;
    socket = undefined;
    markDisconnected();
  };
  ws.onerror = () => {
    if (socket !== ws) return;
    connecting = false;
    socket = undefined;
    ws.close();
    markDisconnected();
    toast.error('Error Connecting');
  };
};

export const Disconnect = () => {
  localStorage.setItem('exadisconnected', 'true');
  manuallyDisconnected.set(true);
  connectionAttempt++;
  connecting = false;
  const currentSocket = socket;
  socket = undefined;
  currentSocket?.close();
  markDisconnected();
};

export let Connect = async (explicit = false) => {
  if (get(manuallyDisconnected) && !explicit) return;
  if (explicit) {
    localStorage.removeItem('exadisconnected');
    manuallyDisconnected.set(false);
  }
  un = localStorage.getItem('exausername') ?? '';
  pw = localStorage.getItem('exapassword') ?? '';

  if (!un || !pw) {
    slocation.goto('/signin');
    return;
  }
  console.log('Signing In');

  if (!(un.length > 5) || !isPasswordLengthValid(pw)) {
    toast.error('Invalid Credentials');
    return;
  }

  if (connecting) return;
  connecting = true;
  const attempt = ++connectionAttempt;
  const previousSocket = socket;
  socket = undefined;
  previousSocket?.close();
  markDisconnected();

  try {
    const response = await fetch('/api/auth', {
      method: 'POST',
      body: JSON.stringify({ data1: un, data2: pw })
    });
    if (!response.ok) throw new Error('Error Authenticating');

    const auth = await response.json();
    if (attempt !== connectionAttempt) return;
    if (typeof auth?.session !== 'string' || typeof auth?.usertype !== 'string') {
      throw new Error('Invalid authentication response');
    }
    localStorage.setItem('exasession', auth.session);
    localStorage.setItem('exausertype', auth.usertype);
    openSocket();
  } catch (err) {
    if (attempt === connectionAttempt) {
      connecting = false;
      markDisconnected();
      toast.error(err instanceof Error ? err.message : 'Error Connecting');
    }
  }
};

export let SocketHandler = (event: MessageEvent) => {
  console.log('On Message:', event.data);
  let msg = JSON.parse(event.data);
  console.log(msg);

  switch (msg.type) {
    case 'resp':
      if (!(msg == null)) {
        let state = msg?.state ?? '';
        let content = msg?.message ?? '';
        if (state === 'error') {
          toast.error(content);
        } else if (state === 'success') {
          toast.success(content);
        } else if (state === 'info') {
          toast.info(content);
        }

        let rl = get(resplist);
        resplist.set({ has: true, data: [msg, ...rl?.data] as RespObject[] });
      } else {
        resplist.set({ has: false, data: [] as RespObject[] });
      }
      break;
    case 'nfn':
      if (!(msg == null)) {
        let rl = get(resplist);
        resplist.set({ has: true, data: [msg, ...rl?.data] as RespObject[] });
      } else {
        resplist.set({ has: false, data: [] as RespObject[] });
      }
      break;
    case 'torrentstream':
      if (!(msg.data == null)) {
        terrormsg.set({ has: false, msg: '' });
        downloadslist.set({ has: true, data: addDownloadRates(msg.data as DlObject[]) });
      } else {
        terrormsg.set({ has: true, msg: 'No Torrents' });
        downloadslist.set({ has: true, data: [] as DlObject[] });
      }
      break;
    case 'torrentinfo':
      if (!(msg.data == null)) {
        terrormsg.set({ has: false, msg: '' });
        torrentinfo.set(addDownloadRates([{
          infohash: msg.data?.infohash,
          name: msg.data?.name,
          bytesread: msg.data?.bytesread,
          bytescompleted: msg.data?.bytescompleted,
          bytesmissing: msg.data?.bytesmissing,
          length: msg.data?.length,
          state: msg.data?.state,
          queued: msg.data?.queued,
          seeding: msg.data?.seeding
        } as DlObject])[0]);
      } else {
        terrormsg.set({ has: true, msg: 'No Torrent Info' });
        torrentinfo.set({} as DlObject);
      }
      break;
    case 'torrentinfostat':
      if (!(msg.data == null)) {
        torctime.set({
          addedat: new Date(msg.data?.AddedAt)?.toLocaleString(),
          startedat: new Date(msg.data?.StartedAt)?.toLocaleString()
        });
      } else {
        torctime.set({ addedat: '', startedat: '' });
      }
      break;
    case 'torrentstats':
      console.log(msg);
      if (!(msg.data == null)) {
        torrentstats.set(msg.data as TorrentStats);
      } else {
        torrentstats.set({} as TorrentStats);
      }
      break;
    case 'fsdirinfo':
      console.log(msg);
      if (!(msg.data == null)) {
        fsdirinfo.set(msg.data as FsFile[]);
      } else {
        fsdirinfo.set([]);
      }
      break;
    case 'torrentfiles':
      console.log(msg);
      if (!(msg.data == null)) {
        torrentfiles.set(msg.data as TorrentFile[]);
      } else {
        torrentfiles.set([]);
      }
      break;
    case 'torrentmetainfo':
      const linkSource = `data:application/x-bittorrent;base64,${msg?.data}`;
      const downloadLink = document.createElement('a');
      downloadLink.href = linkSource;
      downloadLink.download = `${msg?.infohash}.torrent`;
      downloadLink.click();
      break;
    case 'torrentfileinfo':
      console.log(msg);
      if (!(msg.data == null)) {
        torrentfileinfo.set(msg.data as TorrentFile);
      } else {
        torrentfileinfo.set({} as TorrentFile);
      }
      break;
    case 'fsfileinfo':
      console.log(msg);
      if (!(msg.data == null)) {
        fsfileinfo.set(msg.data as FsFile);
      } else {
        fsfileinfo.set({} as FsFile);
      }
      break;
    case 'usersfortorrent':
      console.log(msg);
      if (!(msg.data == null)) {
        usersfortorrent.set(msg.data as string[]);
      } else {
        usersfortorrent.set([]);
      }
      break;
    case 'torrentsforuser':
      console.log(msg);
      if (!(msg.data == null)) {
        torrentsforuser.set(msg.data as string[]);
      } else {
        torrentsforuser.set([]);
      }
      break;
    case 'torcstatus':
      console.log(msg);
      if (!(msg.data == null)) {
        torcstatus.set(msg.data as TorrentStats);
      } else {
        torcstatus.set({});
      }
      break;
    case 'torrentlockstate':
      console.log(msg);
      if (!(msg.data == null)) {
        istrntlocked.set(msg.data === true);
      } else {
        istrntlocked.set(false);
      }
      break;
    case 'userconn':
      console.log(msg);
      if (!(msg.data == null)) {
        userconnlist.set(msg.data as UserConn[]);
      } else {
        userconnlist.set([] as UserConn[]);
      }
      break;
    case 'users':
      console.log(msg);
      if (!(msg.data == null)) {
        userlist.set(msg.data as Userrepr[]);
      } else {
        userlist.set([] as Userrepr[]);
      }
      break;
    case 'engconf':
      console.log(msg);
      if (!(msg.data == null)) {
        engconfig.set(msg.data as TorcSettings);
      } else {
        engconfig.set({} as TorcSettings);
      }
      break;
    case 'machinfo':
      console.log(msg);
      if (!(msg.data == null)) {
        hasMachinfo.set(true);
        machinfo.set(msg.data as DevInfo);
      } else {
        machinfo.set({} as DevInfo);
      }
      break;
    case 'machstats':
      console.log(msg);
      if (!(msg.data == null)) {
        machstats.set(msg.data as DevStats);
      } else {
        machstats.set({} as DevStats);
      }
      break;
    case 'diskusage':
      console.log(msg);
      if (!(msg.data == null)) {
        diskstats.set(msg.data as DiskStats);
      } else {
        diskstats.set({} as DiskStats);
      }
      break;
    case 'version':
      console.log(msg);
      if (!(msg.data == null)) {
        versionchecked.set(true);
        versionstr.set(msg.data as string);
      } else {
        versionstr.set('');
      }
      break;
    case 'nooftrackersintrackerdb':
      console.log(msg);
      if (!(msg.data == null)) {
        nooftrackersintrackerdb.set(msg.data as number);
      } else {
        nooftrackersintrackerdb.set(0);
      }
      break;
    case 'syncstatus': {
      const next: Record<string, SyncJob> = {};
      if (Array.isArray(msg.data)) {
        for (const job of msg.data as SyncJob[]) {
          if (job?.key) next[job.key] = job;
        }
      }
      syncjobs.set(next);
      break;
    }
  }
};

export let SignOut = async () => {
  connectionAttempt++;
  connecting = false;
  const currentSocket = socket;
  socket = undefined;
  currentSocket?.close();
  const logoutRequest = fetch('/api/logout', { method: 'POST' });
  localStorage.removeItem('exausername');
  localStorage.removeItem('exapassword');
  localStorage.removeItem('exasession');
  localStorage.removeItem('exausertype');
  localStorage.removeItem('exadisconnected');
  manuallyDisconnected.set(false);
  clearConnectionData();
  fileviewpath.set('');
  fileviewinfohash.set('');
  fsfileinfo.set({} as FsFile);
  // Remove Cookies
  document.cookie.split(';').forEach((c) => {
    document.cookie = c.replace(/^ +/, '').replace(/=.*/, '=;expires=' + new Date().toUTCString() + ';path=/;SameSite=Lax;');
  });
  isSignedIn.set(false);
  isAdmin.set(false);
  adminmode.set(false);
  isDisConnected.set(false);
  slocation.goto('/signin');
  try {
    const response = await logoutRequest;
    if (!response.ok) throw new Error('Session revocation failed');
  } catch (err) {
    console.error('Sign out request failed', err);
    toast.error('Signed out locally, but the server session could not be revoked.');
  }
};

export let Send = (value: any) => {
  console.log('sending ', value);
  if (socket?.readyState === WebSocket.OPEN) {
    socket.send(JSON.stringify(value));
  }
};

export let fileSize = (b: number) => {
  let u = 0,
    s = 1024;
  while (b >= s || -b >= s) {
    b /= s;
    u++;
  }
  return (u ? b.toFixed(3) + ' ' : b) + ' KMGTPEZY'[u] + 'B';
};

export let fileType = (filepath: string): string => {
  let ext = filepath.split('.').pop();
  let vidext = ['webm', 'mkv', 'flv', 'vob', 'ogv', 'ogg', 'rrc', 'gifv', 'mng', 'mov', 'avi', 'qt', 'wmv', 'yuv', 'rm', 'asf', 'amv', 'mp4', 'm4p', 'm4v', 'mpg', 'mp2', 'mpeg', 'mpe', 'mpv', 'm4v', 'svi', '3gp', '3g2', 'mxf', 'roq', 'nsv', 'flv', 'f4v', 'f4p', 'f4a', 'f4b'];
  let audext = ['aac', 'aiff', 'ape', 'au', 'flac', 'gsm', 'it', 'm3u', 'm4a', 'mid', 'mod', 'mp3', 'mpa', 'pls', 'ra', 's3m', 'sid', 'wav', 'wma', 'xm'];
  if (vidext.includes(ext)) {
    return 'video';
  } else if (audext.includes(ext)) {
    return 'audio';
  }
  return 'unknown';
};
