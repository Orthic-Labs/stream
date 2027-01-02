//! Bounded fan-out over add-ons.

/// Run `jobs` with at most `max_concurrent` at once, keeping order.
pub fn run_bounded<T: Send, R: Send>(
    max_concurrent: usize,
    jobs: Vec<T>,
    work: impl Fn(T) -> R + Sync,
) -> Vec<R> {
    let mut out = Vec::with_capacity(jobs.len());
    let mut jobs = jobs.into_iter().peekable();
    while jobs.peek().is_some() {
        let batch: Vec<T> = jobs.by_ref().take(max_concurrent.max(1)).collect();
        let results: Vec<R> = std::thread::scope(|scope| {
            let handles: Vec<_> = batch
                .into_iter()
                .map(|job| scope.spawn(|| work(job)))
                .collect();
            handles
                .into_iter()
                // A panicking worker is a bug in the engine, not an add-on answer: it propagates as before.
                .map(|h| match h.join() {
                    Ok(result) => result,
                    Err(panic) => std::panic::resume_unwind(panic),
                })
                .collect()
        });
        out.extend(results);
    }
    out
}
