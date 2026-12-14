const sources=[
 {id:'tekapo',name:'特卡波湖',photographer:'Tobias Keller',source_url:'https://unsplash.com/photos/73F4pKoUkM0'},
 {id:'basong',name:'巴松措',photographer:'sayid he',source_url:'https://unsplash.com/photos/rsvaefdQ7G4'},
 {id:'valley',name:'山间湖泊',photographer:'Adriel Kloppenburg',source_url:'https://unsplash.com/photos/EKIyHUrUHWU'},
 {id:'coast',name:'海岸',photographer:'Corey Serravite',source_url:'https://unsplash.com/photos/4QNGng2BEk8'},
 {id:'abstract',name:'雨窗',photographer:'KC Shum',source_url:'https://unsplash.com/photos/Y3aeZqff-Hk'},
];
export const backgroundPhotos=sources.map(p=>({...p,thumbnail_url:'/assets/backgrounds/'+p.id+'-480.webp',image_url:'/assets/backgrounds/'+p.id+'-1600.webp',large_url:'/assets/backgrounds/'+p.id+'-2400.webp'}));
