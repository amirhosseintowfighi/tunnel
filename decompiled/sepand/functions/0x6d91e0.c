// rea decompile_all
// name: main.(*Router).Detach
// address: 0x6d91e0
// body: available
// range: 0x6d91e0-0x6d9348 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__Detach(main_Router *r,int lane)

{
  int extraout_RAX;
  int unaff_R14;
  bool bVar1;
  undefined1 uStack0000000000000000;
  main_Router *pmStack0000000000000008;
  uint uStack0000000000000010;
  undefined1 local_21;
  code *local_20;
  sync_Mutex *local_18;
  code **local_10;
  
  pmStack0000000000000008 = r;
  uStack0000000000000010 = lane;
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  LOCK();
  bVar1 = (pmStack0000000000000008->mu).mu.state == 0;
  if (bVar1) {
    (pmStack0000000000000008->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar1) {
    internal_sync___Mutex__lockSlow(&(pmStack0000000000000008->mu).mu);
  }
  local_20 = main___Router__Detach_deferwrap1;
  local_18 = &pmStack0000000000000008->mu;
  local_10 = &local_20;
  if (((uStack0000000000000010 | 1) != 1) &&
     ((pmStack0000000000000008->bulkCarriers != 2 || (uStack0000000000000010 != 2)))) {
    main___Router__Detach_deferwrap1();
    return;
  }
  if (2 < uStack0000000000000010) {
    runtime_panicBounds();
    runtime_deferreturn();
    return;
  }
  pmStack0000000000000008->active[uStack0000000000000010] = false;
  if (pmStack0000000000000008->laneCancel[uStack0000000000000010] != (context_CancelFunc **)0x0) {
    (**pmStack0000000000000008->laneCancel[uStack0000000000000010])();
  }
  pmStack0000000000000008->generation[uStack0000000000000010] =
       pmStack0000000000000008->generation[uStack0000000000000010] + 1;
  main___flowQueue__clear
            (pmStack0000000000000008->queue,uStack0000000000000010,(int)pmStack0000000000000008);
  pmStack0000000000000008->carrierDiscardedPackets[uStack0000000000000010] =
       pmStack0000000000000008->carrierDiscardedPackets[uStack0000000000000010] + extraout_RAX;
  runtime_selectnbsend
            ((runtime_hchan *)pmStack0000000000000008->notify[uStack0000000000000010],&local_21,
             SUB81(uStack0000000000000010,0));
  (**local_10)();
  return;
}

