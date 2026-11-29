use criterion::{
    BenchmarkId, Criterion, SamplingMode, Throughput, criterion_group, criterion_main,
};
use sha2::{Digest, Sha256};
use std::{hint::black_box, path::Path, time::Duration};
use wasmtime::{Engine, Instance, Linker, Memory, Module, Store, TypedFunc};

const DIFFICULTY: u32 = 18;

type Work = TypedFunc<(u32, u32, u32), u32>;

struct Solver {
    store: Store<()>,
    instance: Instance,
    memory: Memory,
    work: Work,
}

impl Solver {
    fn new(engine: &Engine, tier: &str, data: &[u8]) -> Self {
        let path = Path::new(env!("CARGO_MANIFEST_DIR"))
            .join("../../../web/static/wasm")
            .join(tier)
            .join("sha256.wasm");
        let module = Module::from_file(engine, path).unwrap();
        let mut linker = Linker::new(engine);
        linker
            .func_wrap("anubis", "anubis_update_nonce", |_nonce: u32| {})
            .unwrap();
        let mut store = Store::new(engine, ());
        let instance = linker.instantiate(&mut store, &module).unwrap();
        let memory = instance.get_memory(&mut store, "memory").unwrap();
        let ptr = instance
            .get_typed_func::<(), u32>(&mut store, "data_ptr")
            .unwrap()
            .call(&mut store, ())
            .unwrap();
        memory.write(&mut store, ptr as usize, data).unwrap();
        instance
            .get_typed_func::<u32, ()>(&mut store, "set_data_length")
            .unwrap()
            .call(&mut store, data.len().try_into().unwrap())
            .unwrap();
        let work = instance.get_typed_func(&mut store, "anubis_work").unwrap();
        Self {
            store,
            instance,
            memory,
            work,
        }
    }

    fn solve(&mut self) -> u32 {
        self.work
            .call(&mut self.store, black_box((DIFFICULTY, 0, 1)))
            .unwrap()
    }

    fn result(&mut self) -> [u8; 32] {
        let ptr = self
            .instance
            .get_typed_func::<(), u32>(&mut self.store, "result_hash_ptr")
            .unwrap()
            .call(&mut self.store, ())
            .unwrap();
        let mut hash = [0; 32];
        self.memory
            .read(&self.store, ptr as usize, &mut hash)
            .unwrap();
        hash
    }
}

fn expected_proof(data: &[u8]) -> (u32, [u8; 32]) {
    let use_le = data.last().copied().unwrap_or(0) >= 128;
    for nonce in 0u32..1 << 24 {
        let mut hasher = Sha256::new();
        hasher.update(data);
        hasher.update(if use_le {
            nonce.to_le_bytes()
        } else {
            nonce.to_be_bytes()
        });
        let hash: [u8; 32] = hasher.finalize().into();
        let mut leading = 0;
        for byte in hash {
            leading += byte.leading_zeros();
            if byte != 0 {
                break;
            }
        }
        if leading >= DIFFICULTY {
            return (nonce, hash);
        }
    }
    unreachable!()
}

fn dispatch(c: &mut Criterion) {
    let engine = Engine::default();
    for (order, last) in [("big-endian", 127), ("little-endian", 128)] {
        let mut data = [42; 64];
        data[63] = last;
        let (nonce, hash) = expected_proof(&data);
        let mut group = c.benchmark_group(format!("sha256/{order}"));
        group.sampling_mode(SamplingMode::Flat);
        group.throughput(Throughput::Elements(u64::from(nonce) + 1));
        for (name, tier) in [("sha2", "baseline"), ("simd", "simd128")] {
            let mut solver = Solver::new(&engine, tier, &data);
            assert_eq!(solver.solve(), nonce);
            assert_eq!(solver.result(), hash);
            group.bench_function(BenchmarkId::new(name, "64-bytes"), |b| {
                b.iter(|| black_box(solver.solve()));
            });
            assert_eq!(solver.result(), hash);
        }
        group.finish();
    }
}

criterion_group! {
    name = benches;
    config = Criterion::default()
        .sample_size(20)
        .warm_up_time(Duration::from_secs(1))
        .measurement_time(Duration::from_secs(5));
    targets = dispatch
}
criterion_main!(benches);
