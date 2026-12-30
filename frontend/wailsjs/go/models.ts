export namespace main {
	
	export class BigFile {
	    id: number;
	    path: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new BigFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.size = source["size"];
	    }
	}
	export class Crumb {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Crumb(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class DriveInfo {
	    path: string;
	    label: string;
	    fs: string;
	    total: number;
	    free: number;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new DriveInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.label = source["label"];
	        this.fs = source["fs"];
	        this.total = source["total"];
	        this.free = source["free"];
	        this.type = source["type"];
	    }
	}
	export class ItemInfo {
	    path: string;
	    size: number;
	    files: number;
	    dirs: number;
	    isDir: boolean;
	    pct: number;
	
	    static createFrom(source: any = {}) {
	        return new ItemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.files = source["files"];
	        this.dirs = source["dirs"];
	        this.isDir = source["isDir"];
	        this.pct = source["pct"];
	    }
	}
	export class ViewNode {
	    id: number;
	    n: string;
	    s: number;
	    d?: boolean;
	    f?: number;
	    c?: ViewNode[];
	    os?: number;
	    oc?: number;
	    x?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ViewNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.n = source["n"];
	        this.s = source["s"];
	        this.d = source["d"];
	        this.f = source["f"];
	        this.c = this.convertValues(source["c"], ViewNode);
	        this.os = source["os"];
	        this.oc = source["oc"];
	        this.x = source["x"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class View {
	    root?: ViewNode;
	    crumbs: Crumb[];
	    path: string;
	    dirs: number;
	    isVolume: boolean;
	    atTop: boolean;
	    total: number;
	    free: number;
	
	    static createFrom(source: any = {}) {
	        return new View(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = this.convertValues(source["root"], ViewNode);
	        this.crumbs = this.convertValues(source["crumbs"], Crumb);
	        this.path = source["path"];
	        this.dirs = source["dirs"];
	        this.isVolume = source["isVolume"];
	        this.atTop = source["atTop"];
	        this.total = source["total"];
	        this.free = source["free"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace report {
	
	export class File {
	    path: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new File(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.text = source["text"];
	    }
	}
	export class Version {
	    version: string;
	    latest: string;
	    newer: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.latest = source["latest"];
	        this.newer = source["newer"];
	    }
	}

}

