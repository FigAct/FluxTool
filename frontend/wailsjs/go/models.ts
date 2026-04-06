export namespace services {
	
	export class AvatarInfo {
	    hasAvatar: boolean;
	    data: string;
	    mimeType: string;
	
	    static createFrom(source: any = {}) {
	        return new AvatarInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasAvatar = source["hasAvatar"];
	        this.data = source["data"];
	        this.mimeType = source["mimeType"];
	    }
	}
	export class UserData {
	    id: string;
	    name: string;
	    email: string;
	    hasAvatar: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UserData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.email = source["email"];
	        this.hasAvatar = source["hasAvatar"];
	    }
	}

}

