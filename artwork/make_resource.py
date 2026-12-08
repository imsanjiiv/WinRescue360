"""Generate a Win32 icon resource object with clang targeting Windows x64."""
import struct, pathlib, subprocess, tempfile
root=pathlib.Path(__file__).resolve().parent.parent
ico=(root/'artwork/brand.ico').read_bytes()
_,typ,n=struct.unpack_from('<HHH',ico)
assert typ==1
entries=[]; blobs=[]
for i in range(n):
    w,h,c,r,p,b,s,o=struct.unpack_from('<BBBBHHII',ico,6+16*i)
    entries.append(struct.pack('<BBBBHHIH',w,h,c,r,p,b,s,i+1)); blobs.append(ico[o:o+s])
group=struct.pack('<HHH',0,1,n)+b''.join(entries)
lines=['.section .rsrc,"dr"','base:']
def directory(label, items):
    lines.extend([label+':','.long 0,0','.short 0,0,0,'+str(len(items))])
    for ident,target,sub in items:
        lines.extend([f'.long {ident}',f'.long {target}-base'+('+0x80000000' if sub else '')])
directory('root',[(3,'icons',True),(14,'groups',True)])
directory('icons',[(i+1,f'lang{i}',True) for i in range(n)])
directory('groups',[(1,'g_lang',True)])
for i in range(n): directory(f'lang{i}',[(1033,f'data{i}',False)])
directory('g_lang',[(1033,'g_data',False)])
for i,blob in enumerate(blobs+[group]):
    label=f'data{i}' if i<n else 'g_data'
    lines.extend([label+':',f'.rva blob{i}',f'.long {len(blob)},0,0'])
for i,blob in enumerate(blobs+[group]):
    lines.extend(['.p2align 2',f'blob{i}:'])
    for j in range(0,len(blob),32): lines.append('.byte '+','.join(map(str,blob[j:j+32])))
with tempfile.TemporaryDirectory() as tmp:
    asm=pathlib.Path(tmp)/'resource.s'; asm.write_text('\n'.join(lines)+'\n')
    subprocess.run(['clang','--target=x86_64-w64-windows-gnu','-c',str(asm),'-o',str(root/'brand_windows_amd64.syso')],check=True)
# Go's internal PE linker expects resource relocations against the section
# symbol, with the payload offset stored in the relocation addend.
p=root/'brand_windows_amd64.syso'
b=bytearray(p.read_bytes())
_,ns,_,symoff,nsym,opts,_=struct.unpack_from('<HHIIIHH',b)
for j in range(ns):
    off=20+opts+40*j
    if b[off:off+8].rstrip(b'\0')!=b'.rsrc': continue
    raw,rel=struct.unpack_from('<II',b,off+20)
    nr=struct.unpack_from('<H',b,off+32)[0]
    secsym=next(i for i in range(nsym) if b[symoff+18*i:symoff+18*i+8].rstrip(b'\0')==b'.rsrc')
    for i in range(nr):
        pos=rel+i*10
        addr,idx,kind=struct.unpack_from('<IIH',b,pos)
        assert kind==3
        value=struct.unpack_from('<I',b,symoff+idx*18+8)[0]
        struct.pack_into('<I',b,raw+addr,value)
        struct.pack_into('<I',b,pos+4,secsym)
p.write_bytes(b)
