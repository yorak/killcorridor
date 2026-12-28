"""Films the emulated C64 frame by frame into $FILM/NAME: a picture for every PAL frame, the sound as s.wav."""
import sys,time,os,re,json
G=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))+'/'
sys.path.insert(0,G+'test')
from vh import *
class Rig(Vice):
    def __init__(self,prg,port,name):
        self.dir=os.environ['FILM']+'/'+name+'/'; os.makedirs(self.dir,exist_ok=True); self.n=0; self.log={}
        super().__init__(G+prg,port=port,warp=False,extra=('-sound','-soundrate','48000','-sounddev','wav','-soundarg',self.dir+'s.wav'))
    def fast(self,c,need=b''):
        self.s.sendall((c+'\n').encode()); self.s.settimeout(20); b=b''
        while not (need in b and re.search(rb'\(C:\$[0-9a-f]{4}\) $',b)): b+=self.s.recv(65536)
    def roll(self):
        a=self.L['irq']; m=bytes(self.peek(a,90)); f=self.addr('frame_flag')
        k=m.index(bytes([0x8d,f&255,f>>8]))
        self.cmd('break exec %04x'%(a+k),need=b'BREAK'); self.cmd('x',need=b'Stop on'); self.c0=cycles(self)
    def take(self,n=1,shoot=True):
        for _ in range(n):
            if shoot: self.fast('screenshot "%s" 2'%(self.dir+'%05d.png'%self.n))
            self.fast('x',b'Stop on'); self.inmon=True
            self.n+=1
    def mark(self,**k): self.log[self.n]=k
    def cut(self):
        json.dump(dict(c0=self.c0,c1=cycles(self),n=self.n,log=self.log),open(self.dir+'log.json','w')); self.quit()
