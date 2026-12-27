"""Cuts the six Santas out of the finished painting: santas.py PAINTINGS ENLARGED

Their own layer was drawn in other poses. What differs from all the other layers is a Santa; outlines
drawn by hand tell them apart, and snow left at the edges is taken away.
"""
import sys,cv2,numpy as np
Z,D=sys.argv[1]+'/',sys.argv[2]+'/'
L=lambda n:cv2.imread(Z+n,-1).astype(np.float32)
full=L('defenders_all_layers.jpeg'); clean=L('defenders_background.jpeg')
def over(b,l): a=l[...,3:]/255; return b*(1-a)+l[...,:3]*a
c=clean
for n in ('plumes_background','mg_monsters_and_walls','muzzle_flames_and_explosion','flamethrower_flame','fg_monsters_and_barrier'): c=over(c,L(f'defenders_{n}.png'))
mz=over(clean,L('defenders_muzzle_flames_and_explosion.png')); mz=over(mz,L('defenders_flamethrower_flame.png'))
d=np.minimum.reduce([np.abs(full-x).max(2) for x in (clean,c,mz)]); d=cv2.GaussianBlur(d,(0,0),1.2)
hull=np.zeros(d.shape,np.uint8)
polys=[ # rough outline of each Santa with his gun, back to front
 ('saw',[(548,300),(570,285),(625,290),(645,330),(690,270),(722,278),(700,330),(655,400),(640,440),(560,440),(545,370)]),
 ('flamer',[(738,300),(770,285),(815,290),(830,330),(880,335),(880,365),(840,400),(835,450),(745,450),(725,410)]),
 ('rifle',[(285,355),(400,350),(405,305),(450,300),(475,340),(485,380),(490,430),(470,530),(365,535),(360,480),(380,440),(290,400)]),
 ('minigun',[(376,520),(440,480),(455,450),(480,395),(500,345),(545,340),(580,385),(615,440),(605,500),(615,670),(560,680),(425,670),(425,640),(450,570),(376,575)]),
 ('cane',[(785,530),(800,440),(825,390),(840,370),(885,365),(925,400),(960,375),(1010,385),(1010,470),(950,480),(925,560),(960,650),(880,650),(795,675),(780,640)]),
 ('hood',[(585,710),(600,600),(610,480),(640,430),(660,370),(715,365),(745,410),(790,470),(795,560),(800,735),(740,740),(700,650),(660,715)])]
for _,p in polys: cv2.fillPoly(hull,[np.array(p)],255)
h2=cv2.dilate(hull,np.ones((13,13)))>0
gun=L('defenders_guns.png')[...,3]>128
warm=(full[...,2]-full[...,0])  # snow is blue or pale
m=(h2&((d>34)|((d>18)&(warm>45)))|gun).astype(np.uint8)*255
m=cv2.morphologyEx(m,cv2.MORPH_CLOSE,cv2.getStructuringElement(2,(5,5))); m=cv2.morphologyEx(m,cv2.MORPH_OPEN,cv2.getStructuringElement(2,(3,3)))
m[gun]=255
for inv,lim in ((1,260),(0,160)):
    x=255-m if inv else m
    q,lab,st,_=cv2.connectedComponentsWithStats(x)
    for i in range(1,q):
        if st[i,4]<lim: m[lab==i]=255 if inv else 0

full=cv2.imread(Z+'defenders_all_layers.jpeg').astype(np.float32); alpha=cv2.imread(Z+'defenders_guns.png',-1)[...,3]
P={ # outlines in coordinates of seg.jpg, back to front; y below which bluish pixels are shadow, not Santa
'saw':(400,[(592,190),(618,130),(625,90),(670,80),(715,115),(735,130),(770,160),(790,175),(880,45),(920,60),(900,120),(815,240),(770,310),(800,400),(560,400),(590,300)]),
'flamer':(330,[(945,190),(985,130),(1010,85),(1060,75),(1095,105),(1100,150),(1130,200),(1215,170),(1235,195),(1170,240),(1160,270),(1140,330),(1130,430),(960,430),(985,370),(940,300)]),
'rifle':(470,[(60,250),(85,215),(105,240),(265,235),(268,205),(305,185),(300,120),(345,108),(385,125),(425,185),(410,200),(445,240),(435,300),(440,350),(420,480),(300,470),(300,560),(215,560),(235,430),(270,350),(200,340),(70,275)]),
'minigun':(690,[(238,570),(300,540),(400,470),(375,440),(420,350),(480,290),(470,230),(530,190),(590,220),(615,280),(660,310),(710,400),(690,480),(650,490),(660,600),(705,850),(620,860),(560,700),(450,740),(455,810),(330,835),(370,740),(380,610),(260,650)]),
'cane':(690,[(1055,850),(1055,770),(1100,690),(1110,625),(1100,600),(1070,470),(1120,350),(1125,300),(1190,240),(1290,260),(1290,330),(1345,360),(1440,255),(1505,290),(1500,370),(1430,440),(1410,400),(1370,390),(1375,480),(1300,520),(1370,650),(1400,800),(1290,790),(1280,700),(1160,720),(1120,850)]),
'hood':(760,[(660,920),(700,820),(690,720),(680,480),(720,380),(790,330),(800,260),(880,240),(950,290),(945,330),(1030,430),(1050,600),(1060,625),(1010,640),(1065,750),(1040,800),(1075,970),(990,970),(950,830),(880,800),(800,820),(780,900)])}
q,lab,st,ce=cv2.connectedComponentsWithStats((alpha>60).astype(np.uint8))
front=np.zeros(m.shape,np.uint8); up=cv2.imread(D+'defenders_all_layers.png').astype(np.float32); H,W=up.shape[:2]; 
for n in reversed(P):
    y0,p=P[n]; r=np.zeros(m.shape,np.uint8); cv2.fillPoly(r,[(np.array(p)/2+[260,250]).astype(int)],255)
    a=cv2.bitwise_and(m,r); a[front>0]=0
    yy=np.arange(m.shape[0])[:,None]; sh=(full[...,0]-full[...,2]>6)&(full.max(2)>62)&(yy>250+y0/2); a[sh]=0
    a=cv2.morphologyEx(a,cv2.MORPH_OPEN,cv2.getStructuringElement(2,(3,3)))
    c,l,s,_=cv2.connectedComponentsWithStats(a)
    for i in range(1,c):
        if s[i,4]<200: a[l==i]=0
    front|=cv2.dilate(a,np.ones((2,2)))
    A=cv2.resize(cv2.GaussianBlur(cv2.erode(a,cv2.getStructuringElement(2,(3,3))),(0,0),.8),(W,H),interpolation=cv2.INTER_CUBIC).astype(np.float32)
    A=np.clip((A-90)*2.2,0,255)
    lum=up.max(2); warm=up[...,2]-up[...,0]
    passable=((lum>88)&(warm<62)&(up[...,1]>up[...,2]*.72))|(A<20)
    reach=cv2.distanceTransform((A>128).astype(np.uint8),cv2.DIST_L2,3)<(75 if n in('cane','saw','flamer') else 45)
    ga=cv2.resize(cv2.dilate((alpha>60).astype(np.uint8),np.ones((3,3))),(W,H))>0
    ps=(passable&reach&~ga).astype(np.uint8); ps=cv2.erode(ps,np.ones((3,3))); 
    Y,X=np.mgrid[0:H,0:W]; X=(X/3-260)*2; Y=(Y/3-250)*2
    zone={'cane':(X>1290)&(Y<470),'hood':Y<2000,'minigun':Y<530,'rifle':(Y>195)&(Y<330),'flamer':Y<320,'saw':(X>775)|(X<600)}[n]; ps[~zone]=0; ps[A<20]=1
    c,l,s,_=cv2.connectedComponentsWithStats(ps,connectivity=4); out=l==l[0,0]
    keep=(A>128)&~cv2.dilate(out.astype(np.uint8),np.ones((3,3))).astype(bool)
    keep=cv2.morphologyEx(keep.astype(np.uint8),cv2.MORPH_OPEN,cv2.getStructuringElement(2,(9,9)))|(ga&(A>128)).astype(np.uint8)
    c,l,s,_=cv2.connectedComponentsWithStats(keep)
    for i in range(1,c):
        if s[i,4]<2500: keep[l==i]=0
    A=cv2.GaussianBlur(keep.astype(np.float32)*255,(0,0),1.3)
    cv2.imwrite(D+f'santa_{n}.png',np.dstack([up,A]).astype(np.uint8))
    x,y,w,h=cv2.boundingRect((A>10).astype(np.uint8)); print(n,x//3,y//3,w//3,h//3)

# by hand, in coordinates of the painting
AWAY = {
    "cane": [[(815, 432), (818, 395), (830, 380), (852, 366), (849, 383), (840, 397), (832, 398), (824, 404), (823, 412), (828, 418), (838, 418), (846, 412), (847, 419), (830, 431)], [(894, 376), (908, 385), (908, 418), (916, 420), (914, 429), (903, 424), (898, 416), (898, 392)],
             [(934, 446), (944, 428), (960, 417), (967, 424), (979, 427), (963, 439), (970, 445), (972, 458), (945, 458)], [(987, 443), (996, 433), (1012, 434), (1008, 455), (985, 457)]],
    "saw": [[(562, 338), (562, 318), (574, 308), (573, 325), (575, 339), (570, 346)], [(608, 438), (617, 432), (622, 450), (612, 450)], [(612, 314), (622, 308), (634, 322), (622, 324)]],
    "flamer": [[(762, 302), (772, 287), (800, 284), (798, 291), (780, 294), (768, 306)], [(750, 300), (762, 302), (760, 312), (752, 318)], [(738, 393), (744, 391), (749, 400), (753, 411), (746, 415), (738, 409)], [(790, 434), (770, 468), (806, 470), (805, 452)]],
    "minigun": [[(388, 536), (418, 513), (434, 521), (404, 533)], [(545, 381), (553, 390), (562, 396), (552, 402), (546, 396)]],
    "hood": [[(656, 376), (679, 374), (671, 388), (656, 393)], [(711, 372), (726, 376), (724, 392), (717, 383)]],
    "rifle": [[(449, 331), (464, 344), (453, 348)]],
}
for n, polys in AWAY.items():
    f = D + f"santa_{n}.png"
    im = cv2.imread(f, -1)
    k = im.shape[1] / 1344
    m = np.zeros(im.shape[:2], np.uint8)
    for p in polys:
        cv2.fillPoly(m, [(np.array(p) * k).astype(np.int32)], 255)
    im[..., 3] = (im[..., 3] * (1 - cv2.GaussianBlur(m, (0, 0), 1.5) / 255.)).astype(np.uint8)
    cv2.imwrite(f, im)
