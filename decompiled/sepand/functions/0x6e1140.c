// rea decompile_all
// name: main.(*NativeServer).Serve
// address: 0x6e1140
// body: available
// range: 0x6e1140-0x6e12e4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___NativeServer__Serve(main_NativeServer *n,net_Listener l,error ~r0)

{
  func_net_Conn__error **ppfVar1;
  main_poolSizeChoice mVar2;
  uint8 *puVar3;
  error ~r0_00;
  main_TunConfig *pmVar4;
  int *extraout_RAX;
  int *extraout_RAX_00;
  int *extraout_RAX_01;
  int *piVar5;
  int in_RCX;
  main_TunConfig *pmVar6;
  int in_RBX;
  void *pvVar7;
  main_NativeServer *extraout_RSI;
  main_NativeServer *extraout_RSI_00;
  main_poolSizeChoice *pmVar8;
  main_poolSizeChoice *~r0_01;
  sync_atomic_Int64 *extraout_RDI;
  sync_atomic_Int64 *psVar9;
  sdword sVar10;
  int extraout_R8;
  int extraout_R8_00;
  int iVar11;
  int *extraout_R11;
  undefined8 *extraout_R11_00;
  int unaff_R14;
  net_Listener in_stack_fffffffffffffee0;
  string in_stack_fffffffffffffef0;
  string in_stack_ffffffffffffff00;
  internal_abi_ITab *in_stack_ffffffffffffff10;
  main_poolSizeChoice local_e0;
  int iStack_d8;
  undefined1 local_a0 [152];
  
  while (local_a0 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  pvVar7 = (void *)(n->cfg).Tun.Connections;
  sVar10 = 3;
  pmVar4 = &(n->cfg).Tun;
  ~r0_01 = &local_e0;
  do {
    pmVar8 = ~r0_01;
    pmVar6 = pmVar4;
    mVar2 = pmVar6->BulkCarriers;
    *pmVar8 = pmVar6->Connections;
    pmVar8[1] = mVar2;
    mVar2 = pmVar6->PriorityQueueBytes;
    pmVar8[2] = *(main_poolSizeChoice *)&pmVar6->NativeTunReadBatch;
    pmVar8[3] = mVar2;
    mVar2 = *(main_poolSizeChoice *)&pmVar6->AdaptiveQueueShrink;
    pmVar8[4] = pmVar6->PriorityQueueAgeMS;
    pmVar8[5] = mVar2;
    mVar2 = (pmVar6->Name).len;
    pmVar8[6] = (main_poolSizeChoice)(pmVar6->Name).str;
    pmVar8[7] = mVar2;
    ~r0_01 = pmVar8 + 8;
    sVar10 = sVar10 + -1;
    pmVar4 = (main_TunConfig *)&pmVar6->LocalIP;
  } while (sVar10 != 0);
  mVar2 = (pmVar6->LocalIP).len;
  *~r0_01 = (main_poolSizeChoice)(pmVar6->LocalIP).str;
  pmVar8[9] = mVar2;
  puVar3 = (pmVar6->PeerIP).str;
  pmVar8[9] = (pmVar6->LocalIP).len;
  pmVar8[10] = (main_poolSizeChoice)puVar3;
  if ((int)pvVar7 < 1) {
    if (iStack_d8 == 0) {
      iStack_d8 = 1;
    }
    pvVar7 = (void *)(iStack_d8 + 1);
  }
  runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00abb9c0,true,~r0_01);
  extraout_RAX[1] = in_RBX;
  psVar9 = &n->activeConnections;
  iVar11 = 8;
  if (8 < (int)pvVar7 + 4) {
    iVar11 = (int)pvVar7 + 4;
  }
  piVar5 = extraout_RAX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11 = in_RCX;
    extraout_R11[1] = (int)extraout_RDI;
    piVar5 = extraout_RAX_00;
    n = extraout_RSI;
    psVar9 = extraout_RDI;
    iVar11 = extraout_R8;
  }
  piVar5[2] = in_RCX;
  piVar5[3] = (int)psVar9;
  ppfVar1 = n->configureSocket;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_00 = ppfVar1;
    piVar5 = extraout_RAX_01;
    n = extraout_RSI_00;
    iVar11 = extraout_R8_00;
  }
  piVar5[4] = (int)ppfVar1;
  *piVar5 = iVar11;
  ~r0_00.data = pvVar7;
  ~r0_00.tab = in_stack_ffffffffffffff10;
  net_http___Server__ServeTLS
            (n->http,in_stack_fffffffffffffee0,in_stack_fffffffffffffef0,in_stack_ffffffffffffff00,
             ~r0_00);
  return;
}

