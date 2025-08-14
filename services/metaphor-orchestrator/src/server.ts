import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import * as fs from 'fs';
import * as path from 'path';
import * as http from 'http';

// proto def
const PROTO_PATH = '../../proto/orchestrator.proto';
const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});

const orchestratorProto = grpc.loadPackageDefinition(packageDefinition) as any;

interface Lexicon {
  family: string;
  tokens: string[];
  fallbacks: string[];
}

class MetaphorOrchestrator {
  private lexicons: Map<string, Lexicon> = new Map();
  private defaultFamily: string;

  constructor() {
    this.loadLexicons();
    this.defaultFamily = process.env.FLAG_FAMILY || 'seas';
  }

  private loadLexicons() {
    const lexiconDir = '../../packages/lexicon';
    const families = ['seas', 'stars', 'silos'];
    
    for (const family of families) {
      try {
        const filePath = path.join(__dirname, lexiconDir, `${family}.json`);
        const data = fs.readFileSync(filePath, 'utf-8');
        const lexicon: Lexicon = JSON.parse(data);
        this.lexicons.set(family, lexicon);
      } catch (err) {
        // fallback lexicons for enterprise resilience
        this.lexicons.set(family, {
          family,
          tokens: [`census of ${family}`, `quiet ${family}`, `${family} ledger`, `small ${family} drift`],
          fallbacks: ['whispers', 'softly', 'hums', 'at dawn', 'low light']
        });
      }
    }
  }

  choose(call: any, callback: any) {
    const { intent, theme_override } = call.request;
    
    // feature flag determines theme
    const selectedFamily = theme_override || this.defaultFamily;
    const lexicon = this.lexicons.get(selectedFamily) || this.lexicons.get('seas')!;
    
    // enterprise selection logic (deterministic for consistency)
    const tokens = [...lexicon.tokens];
    if (tokens.length < 4) {
      tokens.push(...lexicon.fallbacks.slice(0, 4 - tokens.length));
    }
    
    const response = {
      family: lexicon.family,
      tokens: tokens.slice(0, 4) // guarantee exactly 4 tokens per spec
    };
    
    callback(null, response);
  }
}

function getServer(): grpc.Server {
  const server = new grpc.Server();
  const orchestrator = new MetaphorOrchestrator();
  
  server.addService(orchestratorProto.haikuql.v1.Orchestrator.service, {
    choose: orchestrator.choose.bind(orchestrator)
  });
  
  return server;
}

function startServer() {
  const server = getServer();
  const port = '50052';
  
  server.bindAsync(`0.0.0.0:${port}`, grpc.ServerCredentials.createInsecure(), () => {
    console.log(`metaphor orchestrator listening on port ${port}`);
    server.start();
  });
  
  // basic metrics endpoint
  const metricsServer = http.createServer((req, res) => {
    if (req.url === '/metrics') {
      res.writeHead(200, { 'Content-Type': 'text/plain' });
      res.end('# metaphor orchestrator metrics\n# TODO: implement prometheus metrics\n');
    } else {
      res.writeHead(404);
      res.end('not found');
    }
  });
  
  metricsServer.listen(9103, () => {
    console.log('metrics server listening on port 9103');
  });
}

if (require.main === module) {
  startServer();
}