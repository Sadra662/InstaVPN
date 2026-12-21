import ctypes as c, sys, struct
from pathlib import Path
from ctypes import wintypes as t
lib=c.WinDLL('kernel32',use_last_error=True)
ptr=c.c_void_p
word=t.WORD
dw=t.DWORD
def fn(name,out,*args):
 f=getattr(lib,name)
 f.argtypes=args
 f.restype=out
 return f
def check(result):
 if not result:raise c.WinError(c.get_last_error())
 return result
openres=fn('LoadLibraryExW',ptr,t.LPCWSTR,ptr,dw)
free=fn('FreeLibrary',t.BOOL,ptr)
get=fn('FindResourceExW',ptr,ptr,ptr,ptr,word)
size=fn('SizeofResource',dw,ptr,ptr)
load=fn('LoadResource',ptr,ptr,ptr)
lock=fn('LockResource',ptr,ptr)
start=fn('BeginUpdateResourceW',ptr,t.LPCWSTR,t.BOOL)
update=fn('UpdateResourceW',t.BOOL,ptr,ptr,ptr,word,ptr,dw)
finish=fn('EndUpdateResourceW',t.BOOL,ptr,t.BOOL)
namesCB=c.WINFUNCTYPE(t.BOOL,ptr,ptr,ptr,ptr)
langCB=c.WINFUNCTYPE(t.BOOL,ptr,ptr,ptr,word,ptr)
namesFn=fn('EnumResourceNamesW',t.BOOL,ptr,ptr,namesCB,ptr)
langFn=fn('EnumResourceLanguagesW',t.BOOL,ptr,ptr,ptr,langCB,ptr)
def key(n):
 return c.cast(c.c_wchar_p(n),ptr) if isinstance(n,str) else n
def res(h,kind,name,lang):
 r=check(get(h,kind,key(name),lang))
 return c.string_at(check(lock(check(load(h,r)))),check(size(h,r)))
def read(path):
 h=check(openres(str(path.resolve()),None,0x22))
 names=[]
 @namesCB
 def group(_,kind,n,u):
  names.append(n if n<=65535 else c.wstring_at(n));return True
 langs=[]
 @langCB
 def language(_,kind,n,lang,u):
  langs.append(lang);return True
 try:
  check(namesFn(h,14,group,None))
  assert len(names)==1,names
  check(langFn(h,14,key(names[0]),language,None))
  assert len(langs)==1,langs
  ln=langs[0]
  children={}
  g=res(h,14,names[0],ln)
  for i in range(struct.unpack_from('<H',g,4)[0]):
   w,y,_,_,_,_,length,rid=struct.unpack_from('<BBBBHHIH',g,6+i*14)
   data=res(h,3,rid,ln)
   assert len(data)==length and w==y
   children[w or 256]=(rid,data)
  return names[0],ln,children
 finally:free(h)
def frames():
 blob=Path('app/windows/runner/resources/app_icon.ico').read_bytes()
 f={}
 for j in range(struct.unpack_from('<H',blob,4)[0]):
  off=6+16*j
  length,pos=struct.unpack_from('<II',blob,off+8)
  data=blob[pos:pos+length]
  w=blob[off] or 256
  assert struct.unpack('>II',data[16:24])==(w,w)
  f[w]=(blob[off:off+12],data)
 return f
def replace_icon(dest):
 name,lang,old=read(dest)
 images=frames()
 assert name==101 and set(old)==set(images)
 g=struct.pack('<HHH',0,1,len(images))
 h=check(start(str(dest.resolve()),False))
 try:
  for w,(info,data) in images.items():
   rid=old[w][0]
   check(update(h,3,rid,lang,data,len(data)))
   g+=info+struct.pack('<H',rid)
  check(update(h,14,name,lang,g,len(g)))
 except BaseException:
  finish(h,True)
  raise
 check(finish(h,False))
 check_icon(dest)
def check_icon(path):
 name,lang,images=read(path)
 expected=frames()
 assert images.keys()==expected.keys(),images.keys()
 assert all(images[k][1]==expected[k][1] for k in images),path
 print("Verified",path.name,"icon group",name,lang,sorted(images))
if __name__=='__main__':
 for f in sys.argv[1:]:
  p=Path(f)
  name,lang,images=read(p)
  print(p,name,lang,[str(k)+'@'+str(v[0]) for k,v in images.items()])
