// rea decompile_all
// name: main.(*PoolRouter).Attach
// address: 0x6d4620
// body: available
// range: 0x6d4620-0x6d47ba inclusive
// range: 0x6d47d5-0x6d47f3 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Restarted to delay deadcode elimination for space: stack */

void main___PoolRouter__Attach(main_PoolRouter *p,int slot,error ~r0)

{
  int extraout_RAX;
  runtime_funcval *extraout_RAX_00;
  runtime_funcval *extraout_RAX_01;
  runtime_funcval *fn;
  void *~r0_00;
  undefined8 *extraout_R11;
  int unaff_R14;
  bool bVar1;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffa8;
  error ~r0_local;
  code *local_20;
  main_PoolRouter *local_18;
  code **local_10;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  LOCK();
  bVar1 = (p->mu).mu.state == 0;
  if (bVar1) {
    (p->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar1) {
    internal_sync___Mutex__lockSlow((internal_sync_Mutex *)p);
  }
  local_20 = main___PoolRouter__Attach_deferwrap1;
  local_10 = &local_20;
  local_18 = p;
  if (((p->closed != false) || (slot < 0)) || ((p->children).len <= slot)) {
    main___PoolRouter__Attach_deferwrap1();
    return;
  }
                    /* Unresolved local var: error err@[???] */
  main___Router__Attach((p->children).array[slot],0,in_stack_ffffffffffffffa8);
  if (extraout_RAX != 0) {
    (**local_10)();
    return;
  }
  if ((p->started == false) && (p->read != (func___uint8___int__error_ **)0x0)) {
    p->started = true;
    sync___WaitGroup__Add(&p->wg,1);
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99d18,true,~r0_00);
    extraout_RAX_00->fn = (uintptr)main___PoolRouter__Attach_gowrap2;
    fn = extraout_RAX_00;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier1();
      *extraout_R11 = p;
      fn = extraout_RAX_01;
    }
    fn[1].fn = (uintptr)p;
    runtime_newproc(fn);
  }
  (**local_10)();
  return;
}

