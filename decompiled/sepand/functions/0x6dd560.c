// rea decompile_all
// name: main.(*Router).ConfigureBulkCarriers
// address: 0x6dd560
// body: available
// range: 0x6dd560-0x6dd6d3 inclusive
// range: 0x6dd6e9-0x6dd706 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Restarted to delay deadcode elimination for space: stack */

void main___Router__ConfigureBulkCarriers(main_Router *r,int count,error ~r0)

{
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  void *in_RDI;
  void *extraout_RDI;
  void *extraout_RDI_00;
  int unaff_R14;
  bool bVar1;
  undefined1 uStack0000000000000000;
  error ~r0_local;
  code *local_20;
  sync_Mutex *local_18;
  code **local_10;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_00;
  }
  if ((count != 1) && (count != 2)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX[1] = 0x1c;
    *extraout_RAX = &DAT_00764ec0;
    return;
  }
  LOCK();
  bVar1 = (r->mu).mu.state == 0;
  if (bVar1) {
    (r->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar1) {
    internal_sync___Mutex__lockSlow(&(r->mu).mu);
    in_RDI = extraout_RDI;
  }
  local_20 = main___Router__ConfigureBulkCarriers_deferwrap1;
  local_18 = &r->mu;
  local_10 = &local_20;
  if ((r->started == false) && (r->closed == false)) {
    r->bulkCarriers = count;
    r->queue->bulkCarriers = count;
    main___Router__ConfigureBulkCarriers_deferwrap1();
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
  extraout_RAX_00[1] = 0x34;
  *extraout_RAX_00 = &DAT_00771036;
  (**local_10)();
  return;
}

