export namespace hashTool {
	
	export class HashResult {
	    filePath: string;
	    algorithm: string;
	    expected: string;
	    actual: string;
	    match: boolean;
	    error?: string;
	    fileSize: number;
	
	    static createFrom(source: any = {}) {
	        return new HashResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filePath = source["filePath"];
	        this.algorithm = source["algorithm"];
	        this.expected = source["expected"];
	        this.actual = source["actual"];
	        this.match = source["match"];
	        this.error = source["error"];
	        this.fileSize = source["fileSize"];
	    }
	}

}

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

export namespace tools {
	
	export class Tool {
	    id: string;
	    name: string;
	    description: string;
	    category: string;
	    icon: string;
	    isBuiltin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Tool(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.category = source["category"];
	        this.icon = source["icon"];
	        this.isBuiltin = source["isBuiltin"];
	    }
	}

}

