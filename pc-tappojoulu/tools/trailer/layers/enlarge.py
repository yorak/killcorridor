"""Enlarges the paintings three times: enlarge.py MODELDIR OUTDIR FILE...

MODELDIR holds realesr-animevideov3-x4.{param,bin}, for instance out of the wheel realesrgan_ncnn_py.
"""
import sys,glob,os,time,numpy as np,cv2,ncnn
from PIL import Image
M=glob.glob(sys.argv[1]+'/**/realesr-animevideov3-x4.param',recursive=True)[0]
net=ncnn.Net(); net.opt.num_threads=4; net.opt.use_fp16_arithmetic=False; net.load_param(M); net.load_model(M[:-5]+'bin')
def run(rgb):  # HxWx3 float 0..1 -> 4x, tiled
    h,w=rgb.shape[:2]; T,P=192,12; out=np.zeros((h*4,w*4,3),np.float32); pad=np.pad(rgb,((P,P+T),(P,P+T),(0,0)),'reflect')
    for y in range(0,h,T):
        for x in range(0,w,T):
            t=pad[y:y+T+2*P,x:x+T+2*P]
            if t.std()<1e-4: r=np.repeat(np.repeat(t,4,0),4,1)
            else:
                ex=net.create_extractor(); A=np.ascontiguousarray(t.transpose(2,0,1)); I=ncnn.Mat(A).clone(); ex.input('data',I); o=ex.extract('output')[1]; r=np.array(o,copy=True).transpose(1,2,0)
            r=r[P*4:(P+T)*4,P*4:(P+T)*4]; hh,ww=min(T,h-y)*4,min(T,w-x)*4; out[y*4:y*4+hh,x*4:x*4+ww]=r[:hh,:ww]
    return out.clip(0,1)
for f in sys.argv[3:]:
    t=time.time(); im=Image.open(f); a=None
    x=np.array(im.convert('RGBA')).astype(np.float32)/255; rgb,al=x[...,:3],x[...,3]
    if im.mode=='RGBA':   # bleed colour outwards so that edges do not go dark
        k=al[...,None]; acc=rgb*k; wt=k.copy()
        fill=rgb.copy(); 
        for s in (2,6,20,60):
            c=cv2.GaussianBlur(rgb*k,(0,0),s); w=cv2.GaussianBlur(al,(0,0),s)[...,None]
            m=(wt<.02)&(w>1e-3); fill=np.where(m,c/np.maximum(w,1e-6),fill); wt=np.where(m,1,wt)
        rgb=np.where(k>.02,rgb,fill)
        a=run(np.repeat(al[...,None],3,2)).mean(2)
    r=run(rgb)[...,::-1]
    if a is not None: r=np.dstack([r,a])
    r=cv2.resize(r,None,fx=.75,fy=.75,interpolation=cv2.INTER_AREA)
    n=os.path.splitext(os.path.basename(f))[0]; cv2.imwrite(f'{sys.argv[2]}/{n}.png',(r*255+.5).astype(np.uint8)); print(n,round(time.time()-t),flush=True)
