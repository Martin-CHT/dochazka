"""Build Windows amd64 COFF .rsrc icon object from provided ICO, without external tools."""
import struct as s
from pathlib import Path
p=Path(__file__).parent
ico=(p/'logo.ico').read_bytes();reserved,typ,n=s.unpack_from('<HHH',ico)
assert reserved==0 and typ==1
images=[];group=bytearray(s.pack('<HHH',0,1,n))
for i in range(n):
    w,h,c,r,planes,bits,size,off=s.unpack_from('<BBBBHHII',ico,6+i*16)
    images.append(ico[off:off+size]);group+=s.pack('<BBBBHHIH',w,h,c,r,planes,bits,size,i+1)
# Directory tree: RT_ICON -> individual IDs -> language; RT_GROUP_ICON -> 1 -> language.
root={3:{i+1:{0:blob} for i,blob in enumerate(images)},14:{1:{0:bytes(group)}}}
raw=bytearray();leaves=[]
def reserve(n):
    x=len(raw);raw.extend(b'\0'*n);return x
def directory(tree):
    off=reserve(16+8*len(tree));s.pack_into('<HH',raw,off+12,0,len(tree))
    for i,(ident,v) in enumerate(sorted(tree.items())):
        if isinstance(v,dict): target=0x80000000|directory(v)
        else:target=reserve(16);leaves.append((target,v))
        s.pack_into('<II',raw,off+16+i*8,ident,target)
    return off
assert directory(root)==0
rel=[]
for dataoff,data in leaves:
    while len(raw)%4:raw.append(0)
    off=len(raw);raw.extend(data);s.pack_into('<IIII',raw,dataoff,off,len(data),0,0);rel.append(s.pack('<IIH',dataoff,0,3))
# COFF file header, one section header, raw, relocations, one static section symbol, string table.
rawptr=60;relptr=rawptr+len(raw);symptr=relptr+10*len(rel)
header=s.pack('<HHIIIHH',0x8664,1,0,symptr,1,0,0)
section=s.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,len(raw),rawptr,relptr,0,len(rel),0,0x40000040)
symbol=s.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,0)
(p/'icon_windows_amd64.syso').write_bytes(header+section+raw+b''.join(rel)+symbol+s.pack('<I',4))
