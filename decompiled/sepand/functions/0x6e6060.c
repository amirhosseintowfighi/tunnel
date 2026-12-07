// rea decompile_all
// name: main.(*Router).Close.func1
// address: 0x6e6060
// body: available
// range: 0x6e6060-0x6e620a inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___Router__Close_func1(void)

{
  sdword *psVar1;
  sdword sVar2;
  undefined8 extraout_RAX;
  runtime_funcval *extraout_RAX_00;
  runtime_funcval *extraout_RAX_01;
  runtime_funcval *fn;
  uintptr extraout_RCX;
  uintptr uVar3;
  int unaff_RDX;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 uVar4;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *extraout_RDI_01;
  void *~r0;
  undefined8 *extraout_R11;
  uintptr *extraout_R11_00;
  int unaff_R14;
  bool bVar5;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffc0;
  undefined1 local_19;
  uintptr local_18;
  internal_sync_Mutex *local_10;
  
                    /* Unresolved local var: main.Router * r@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  local_18 = *(uintptr *)(unaff_RDX + 8);
  local_10 = (internal_sync_Mutex *)(local_18 + 0x40);
  LOCK();
  bVar5 = *(sdword *)(local_18 + 0x40) == 0;
  if (bVar5) {
    *(sdword *)(local_18 + 0x40) = 1;
  }
  UNLOCK();
  if (!bVar5) {
    internal_sync___Mutex__lockSlow(local_10);
  }
  *(undefined1 *)(local_18 + 0x161) = 1;
  *(undefined2 *)(local_18 + 0xc0) = 0;
  *(undefined1 *)(local_18 + 0xc2) = 0;
  main___flowQueue__clear(*(main_flowQueue **)(local_18 + 0x48),0,local_18);
  main___flowQueue__clear(*(main_flowQueue **)(local_18 + 0x48),1,local_18);
  main___flowQueue__clear(*(main_flowQueue **)(local_18 + 0x48),2,local_18);
  runtime_selectnbsend(*(runtime_hchan **)(local_18 + 0x140),&local_19,SUB81(local_18,0));
  runtime_selectnbsend(*(runtime_hchan **)(local_18 + 0x130),&local_19,SUB81(local_18,0));
  runtime_selectnbsend(*(runtime_hchan **)(local_18 + 0x138),&local_19,SUB81(local_18,0));
                    /* Unresolved local var: int32 new@[???] */
  LOCK();
  psVar1 = (sdword *)(local_18 + 0x40);
  sVar2 = *psVar1;
  *psVar1 = *psVar1 + -1;
  UNLOCK();
  if ((sdword)(sVar2 + -1) != 0) {
    internal_sync___Mutex__unlockSlow(local_10,sVar2 + -1);
  }
  (*(code *)**(undefined8 **)(local_18 + 0x158))();
  ~r0 = extraout_RDI;
  if (*(undefined8 **)(local_18 + 0x20) != (undefined8 *)0x0) {
    os___file__close((os_file *)**(undefined8 **)(local_18 + 0x20),in_stack_ffffffffffffffc0);
    *(undefined8 *)(local_18 + 0x1d8) = extraout_RAX;
    uVar3 = local_18;
    uVar4 = extraout_RBX;
    ~r0 = extraout_RDI_00;
    if (runtime_writeBarrier._0_4_ != 0) {
      uVar4 = *(undefined8 *)(local_18 + 0x1e0);
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RBX_00;
      extraout_R11[1] = uVar4;
      uVar3 = extraout_RCX;
      uVar4 = extraout_RBX_00;
      ~r0 = extraout_RDI_01;
    }
    *(undefined8 *)(uVar3 + 0x1e0) = uVar4;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99d98,true,~r0);
  extraout_RAX_00->fn = (uintptr)main___Router__Close_func1_1;
  fn = extraout_RAX_00;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_00 = local_18;
    fn = extraout_RAX_01;
  }
  fn[1].fn = local_18;
  runtime_newproc(fn);
  return;
}

