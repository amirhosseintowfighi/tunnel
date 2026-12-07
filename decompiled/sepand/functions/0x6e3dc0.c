// rea decompile_all
// name: main.(*NativeServer).attachLane
// address: 0x6e3dc0
// body: available
// range: 0x6e3dc0-0x6e4279 inclusive
// range: 0x6e4294-0x6e42c5 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: err.itab */

void main___NativeServer__attachLane
               (main_NativeServer *n,context_Context ctx,int lane,func__ **~r0,error ~r1)

{
  error eVar1;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *puVar2;
  undefined8 *extraout_RAX_05;
  int iVar3;
  internal_sync_Mutex *m;
  internal_sync_Mutex in_RDI;
  void *~r0_00;
  void *~r0_01;
  void *extraout_RDI;
  void *~r0_02;
  void *~r0_03;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  int unaff_R14;
  bool bVar4;
  undefined1 auVar5 [16];
  undefined1 uStack0000000000000000;
  net_Conn in_stack_ffffffffffffff80;
  string in_stack_ffffffffffffff90;
  undefined7 uStack_60;
  uintptr err_itab;
  error ~r1_local;
  func__ **~r0_local;
  uint8 *err_data;
  code *local_28;
  internal_sync_Mutex *local_20;
  undefined8 local_18;
  code **local_10;
  
                    /* Unresolved local var: sync.Once * &once@[???]
                       Unresolved local var: main.priorityConnection * state@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (((n->cfg).Tun.Connections == 0) && ((n->cfg).PriorityTCPCongestion.len == 0)) {
    iVar3 = (n->cfg).Tun.BulkCarriers;
    if (iVar3 == 0) {
      iVar3 = 1;
    }
    bVar4 = iVar3 == 1;
  }
  else {
    bVar4 = false;
  }
  if (bVar4) {
                    /* Unresolved local var: error err@[???] */
    iVar3 = (*(code *)((n->router).tab)->Fun[0])((n->router).data,in_RDI);
    if (iVar3 != 0) {
      return;
    }
    runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00aa7d60,true,~r0_00);
    *extraout_RAX = main___NativeServer__attachLane_func1;
    puVar2 = extraout_RAX;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier1();
      *extraout_R11 = n;
      puVar2 = extraout_RAX_00;
    }
    puVar2[1] = n;
    *(internal_sync_Mutex *)(puVar2 + 2) = in_RDI;
    return;
  }
  auVar5 = (**(code **)(lane + 0x30))(~r0,&DAT_00a909c0,&runtime_zerobase);
  m = auVar5._8_8_;
  if (((auVar5._0_8_ != &DAT_00a48970) || (m[3] == (internal_sync_Mutex)0x0)) ||
     (m[1] == (internal_sync_Mutex)0x0)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
    extraout_RAX_05[1] = 0x1c;
    *extraout_RAX_05 = &DAT_00764f14;
    return;
  }
  LOCK();
  bVar4 = m->state == 0;
  if (bVar4) {
    m->state = 1;
  }
  UNLOCK();
  ~r0_02 = ~r0_01;
  if (!bVar4) {
    internal_sync___Mutex__lockSlow(m);
    ~r0_02 = extraout_RDI;
  }
  local_28 = main___NativeServer__attachLane_deferwrap1;
  local_10 = &local_28;
  local_20 = m;
  if (((*(char *)((int)&m[6].state + 2) != '\0') || ((char)m[6].state != '\0')) ||
     ((m[5] != (internal_sync_Mutex)0xffffffffffffffff && (in_RDI != m[5])))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_02);
    extraout_RAX_01[1] = 0x29;
    *extraout_RAX_01 = &DAT_0076c8cf;
    (**local_10)();
    return;
  }
  m[5] = in_RDI;
  if ((((n->cfg).Tun.Connections == 0) && (in_RDI == (internal_sync_Mutex)0x1)) &&
     (((n->cfg).PriorityTCPCongestion.len != 0 && (*(char *)((int)&m[6].state + 1) == '\0')))) {
                    /* Unresolved local var: error err@[???] */
    eVar1.tab._7_1_ = 1;
    eVar1.tab._0_7_ = uStack_60;
    eVar1.data = (void *)err_itab;
    iVar3 = (**n->configurePriority)(in_stack_ffffffffffffff80,in_stack_ffffffffffffff90,eVar1);
    if (iVar3 != 0) {
      *(undefined1 *)((int)&m[6].state + 2) = 1;
      (**(code **)((int)m[1] + 0x18))(m[2]);
      (**local_10)();
      return;
    }
    *(undefined1 *)((int)&m[6].state + 1) = 1;
                    /* Unresolved local var: error err@[???] */
  }
  auVar5 = (*(code *)((n->router).tab)->Fun[0])((n->router).data,in_RDI);
  if (auVar5._0_8_ != 0) {
    (**local_10)();
    return;
  }
  *(undefined1 *)&m[6].state = 1;
  runtime_newobject((internal_abi_Type *)&DAT_00aab948,auVar5._8_8_);
  local_18 = extraout_RAX_02;
  runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ab6da0,true,~r0_03);
  *extraout_RAX_03 = main___NativeServer__attachLane_func2;
  puVar2 = extraout_RAX_03;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier3();
    *extraout_R11_00 = local_18;
    extraout_R11_00[1] = n;
    extraout_R11_00[2] = m;
    puVar2 = extraout_RAX_04;
  }
  puVar2[1] = local_18;
  puVar2[2] = n;
  *(internal_sync_Mutex *)(puVar2 + 3) = in_RDI;
  puVar2[4] = m;
  (**local_10)();
  return;
}

