// rea decompile_all
// name: main.(*limitedListener).Accept
// address: 0x6e2840
// body: available
// range: 0x6e2840-0x6e293e inclusive
// range: 0x6e2940-0x6e29a4 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___limitedListener__Accept(main_limitedListener *l,net_Conn ~r0,error ~r1)

{
  sync_atomic_Int64 *psVar1;
  int extraout_RAX;
  int iVar2;
  int *extraout_RAX_00;
  int *extraout_RAX_01;
  int *extraout_RAX_02;
  int *piVar3;
  int extraout_RCX;
  undefined **ppuVar4;
  int extraout_RBX;
  void *~r0_00;
  int iVar5;
  int *extraout_R11;
  undefined8 *extraout_R11_00;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  net_Conn in_stack_ffffffffffffffc8;
  error in_stack_ffffffffffffffd8;
  uintptr c_itab;
  uint8 *c_data;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  while( true ) {
    while( true ) {
      (*(code *)((l->Listener).tab)->Fun[0])((l->Listener).data);
      if (extraout_RCX != 0) {
        return;
      }
      psVar1 = l->count;
      LOCK();
      iVar2 = psVar1->v;
      psVar1->v = psVar1->v + 1;
      UNLOCK();
      iVar5 = 8;
      if (8 < l->limit) {
        iVar5 = l->limit;
      }
      if (iVar2 + 1 <= iVar5) break;
      LOCK();
      l->count->v = l->count->v + -1;
      UNLOCK();
      (**(code **)(extraout_RAX + 0x18))(extraout_RBX);
    }
    ppuVar4 = l->configure;
    if ((func_net_Conn__error **)ppuVar4 == (func_net_Conn__error **)0x0) {
      ppuVar4 = &PTR_main_configureAcceptedTCP_00ad4e48;
    }
                    /* Unresolved local var: error err@[???] */
    iVar2 = (*(code *)*ppuVar4)(in_stack_ffffffffffffffc8,in_stack_ffffffffffffffd8);
    if (iVar2 == 0) break;
    LOCK();
    l->count->v = l->count->v + -1;
    UNLOCK();
    (**(code **)(extraout_RAX + 0x18))(extraout_RBX);
  }
  runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ac0ea8,true,~r0_00);
  *extraout_RAX_00 = extraout_RAX;
  piVar3 = extraout_RAX_00;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = extraout_RBX;
    piVar3 = extraout_RAX_01;
  }
  piVar3[1] = extraout_RBX;
  psVar1 = l->count;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_00 = psVar1;
    piVar3 = extraout_RAX_02;
  }
  piVar3[2] = (int)psVar1;
  return;
}

