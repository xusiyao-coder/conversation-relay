from pathlib import Path
from zipfile import ZipFile,ZIP_DEFLATED
import struct,subprocess,hashlib,sys,os
out=Path('output')
work=Path('work')
win='对话接力-1.1.0-Windows-x64.zip'
mac='对话接力-1.1.0-macOS.dmg'
exe=work/'对话接力.exe'
mods=work/'modules'
def licensefile(path):
 for name in ['LICENSE','LICENSE.txt','LICENSE.md']:
  p=path/name
  if p.is_file():return p.read_text()
 raise RuntimeError(path)
notices=['Go\n'+licensefile(work/'go')]
def find(pattern):
 f=list(mods.glob(pattern))
 assert len(f)==1,pattern
 return f[0]
sdk=find('github.com/jchv/go-webview2@*')/'webviewloader/sdk'
notices.append('Microsoft WebView2 SDK\n'+licensefile(sdk))
for p in ['github.com/!microsoft/go-winio@*','github.com/jchv/go-webview2@*','github.com/jchv/go-winloader@*','github.com/ncruces/go-sqlite3@*','github.com/ncruces/go-sqlite3-wasm/v6@*','github.com/ncruces/go-sqlite3-wasm/v6@*/parser','github.com/ncruces/julianday@*','golang.org/x/sys@*']:
 f=find(p)
 notices.append(str(f.relative_to(mods)).replace('!microsoft','Microsoft')+'\n'+licensefile(f))
entries={'对话接力.exe':exe.read_bytes(),'WebView2Loader.dll':(sdk/'x64/WebView2Loader.dll').read_bytes(),'使用说明.html':(work/'WinGuide.html').read_bytes(),'ThirdPartyNotices.txt':'\r\n\r\n'.join(notices).encode()}
with ZipFile(out/win,'w',ZIP_DEFLATED,compresslevel=8) as z:
 for name,data in entries.items():z.writestr('对话接力/'+name,data)
with ZipFile(out/win) as z:
 assert z.testzip()==None and len(z.filelist)==4
 for name,data in entries.items():assert z.read('对话接力/'+name)==data
def audit(d):
 for pat in ('/Users/example/private-project','SYNTHETIC_PRIVATE_TITLE','BEGIN OPENSSH PRIVATE KEY'):
  assert pat.encode() not in d and pat.encode('utf-16le') not in d,pat
for data in entries.values():audit(data)
pe=entries['对话接力.exe']
h=struct.unpack_from('<I',pe,60)[0]
assert pe[h:h+6]==b'PE\0\0\x64\x86' and struct.unpack_from('<H',pe,h+92)[0]==2
assert '对话接力'.encode('utf-16le') in pe
for p in Path('src/Windows/assets/Chrome').iterdir():assert p.read_bytes() in pe
assert Path('src/Windows/assets/desktop.html').read_bytes() in pe
if len(sys.argv)>1:
 disk=Path(sys.argv[1])
 bundle=disk/'对话接力.app/Contents'
 files=[p for p in bundle.rglob('*') if p.is_file()]
 assert len(files)==18 and os.readlink(disk/'Applications')=='/Applications'
 for p in files:audit(p.read_bytes())
 assert (disk/'使用说明.html').read_bytes()==(work/'MacGuide.html').read_bytes()
 for name in ('Relay','RelayHost'):
  archs=subprocess.check_output(['lipo','-archs',str(bundle/'MacOS'/name)]).decode()
  assert set(archs.split())=={'arm64','x86_64'}
 for kind in ['Web','Chrome']:
  for p in (bundle/'Resources'/kind).iterdir():assert p.read_bytes()==(Path('src')/kind/p.name).read_bytes()
for path in (out/win,out/mac):print(path,path.stat().st_size)
(out/'SHA256.txt').write_text(''.join(hashlib.sha256((out/p).read_bytes()).hexdigest()+'  '+p+'\n' for p in (mac,win)))
print('PASS: Windows PE and embedded files, ZIP integrity, distribution privacy, checksums')
