// rea decompile_all
// name: main.(*Router).begin
// address: 0x6da2c0
// body: available
// range: 0x6da2c0-0x6da578 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Restarted to delay deadcode elimination for space: stack */

void main___Router__begin
               (main_Router *r,int lane,bool receive,uint64 ~r0,context_Context ~r1,error ~r2)

{
  undefined8 *extraout_RAX;
  bool *~r0_00;
  int unaff_R14;
  bool bVar1;
  undefined1 uStack0000000000000000;
  uint64 ~r0_local;
  error ~r2_local;
  context_Context ~r1_local;
  code *local_20;
  sync_Mutex *local_18;
  code **local_10;
  
                    /* Unresolved local var: bool[3] * workers@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  LOCK();
  bVar1 = (r->mu).mu.state == 0;
  if (bVar1) {
    (r->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar1) {
    internal_sync___Mutex__lockSlow(&(r->mu).mu);
  }
  local_20 = main___Router__begin_deferwrap1;
  local_18 = &r->mu;
  local_10 = &local_20;
  if ((((lane | 1U) == 1) || ((r->bulkCarriers == 2 && (lane == 2)))) && (r->closed == false)) {
    if (2 < (uint)lane) {
      runtime_panicBounds();
      runtime_deferreturn();
      return;
    }
    if (r->active[lane] != false) {
      ~r0_00 = r->sending;
      if (receive) {
        ~r0_00 = r->receiving;
      }
      if (~r0_00[lane] == false) {
        ~r0_00[lane] = true;
        sync___WaitGroup__Add(&r->wg,1);
        (**local_10)();
        return;
      }
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
      extraout_RAX[1] = 0x22;
      *extraout_RAX =
           "packet lane worker already runningcertificate paths must be absolute: day-of-year does not match monthflag provided but not defined: -%shttp: connection has been hijackedhttp: invalid Content-Length of %qBaseContext returned a nil contexttoo many references: cannot spliceslice bounds out of range [:%x:%y]slice bounds out of range [%x:%y:]SIGURG: urgent condition on socketruntime: standard file descriptor out of memory allocating allArenas... too many potential issues ...\n/gc/finalizers/executed:finalizers/memory/classes/heap/objects:bytesruntime.SetFinalizer: cannot pass attempt to drain too many elementsspmc capacity must be a power of 2too many pages allocated in chunk?mspan.ensureSwept: m is not lockedruntime: netpollBreak write failedforEachP: sched.safePointWait != 0schedule: spinning with local workentersyscallblock inconsistent bp entersyscallblock inconsistent sp runtime: g is running but p is notinvalid timer channel: no capacityexpected an RSA public key, got %Tconnection doesn\'t support Ed25519tls: malformed key_share extensionTLS 1.3, server CertificateVerify"
      ;
      (**local_10)();
      return;
    }
  }
  main___Router__begin_deferwrap1();
  return;
}

