// rea decompile_all
// name: main.NewPoolRouter
// address: 0x6d4240
// body: available
// range: 0x6d4240-0x6d4604 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_NewPoolRouter(os_File *tun,main_Policy *inbound,main_Policy *outbound,main_TunConfig c,
                       main_PoolRouter *~r0,error ~r1)

{
  __bool adaptiveQueueShrink;
  runtime_slice ~r0_00;
  int extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined1 *extraout_RAX_02;
  uint uVar1;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *puVar2;
  void *extraout_RAX_05;
  void *extraout_RAX_06;
  void *oldPtr;
  undefined8 *extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  undefined8 extraout_RAX_09;
  undefined8 extraout_RAX_10;
  undefined8 uVar3;
  int iVar4;
  undefined1 *extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  void *extraout_RCX_03;
  func________uint8__error_ **extraout_RCX_04;
  func________uint8__error_ **extraout_RCX_05;
  func________uint8__error_ **~r0_01;
  os_File *poVar5;
  undefined1 *puVar6;
  uint extraout_RBX;
  uint extraout_RBX_00;
  uint extraout_RBX_01;
  int extraout_RBX_02;
  int extraout_RBX_03;
  undefined8 extraout_RSI;
  undefined8 extraout_RSI_00;
  undefined8 extraout_RSI_01;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *pvVar7;
  void *extraout_RDI_01;
  void *extraout_RDI_02;
  void *extraout_RDI_03;
  void *extraout_RDI_04;
  void *extraout_RDI_05;
  void *extraout_RDI_06;
  void *extraout_RDI_07;
  main_PoolRouter *extraout_RDI_08;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  uint uVar8;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffff88;
  int in_stack_ffffffffffffff98;
  bool local_29;
  int local_28;
  uint local_20;
  int local_18;
  undefined1 *local_10;
  
                    /* Unresolved local var: main.PoolRouter * p@[???]
                       Unresolved local var: int count@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    ~r0 = extraout_RDI_08;
  }
  if (0x1f < c.Connections - 1U) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0);
    extraout_RAX_01[1] = 0x19;
    *extraout_RAX_01 = &DAT_00763452;
    return;
  }
  local_20 = c.Connections;
  runtime_newobject((internal_abi_Type *)&DAT_00ac3cc0,inbound);
  local_18 = extraout_RAX;
  pvVar7 = extraout_RDI;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = tun;
    local_18 = extraout_RAX_00;
    pvVar7 = extraout_RDI_00;
  }
  *(os_File **)(local_18 + 8) = tun;
  iVar4 = 0;
  poVar5 = tun;
                    /* Unresolved local var: int slot@[???] */
  while (iVar4 < (int)local_20) {
    local_29 = false;
    adaptiveQueueShrink.cap = in_stack_ffffffffffffff98;
    adaptiveQueueShrink.array = (bool *)in_stack_ffffffffffffff88.tab;
    adaptiveQueueShrink.len = (int)in_stack_ffffffffffffff88.data;
    local_28 = iVar4;
    main_NewRouter((os_File *)0x0,inbound,outbound,100.0,c.MTU,c.BatchBytes,adaptiveQueueShrink,
                   (main_Router *)&local_29);
    *extraout_RAX_02 = 1;
    *(uint *)(extraout_RAX_02 + 8) = local_20;
    *(int *)(extraout_RAX_02 + 0x10) = local_28;
    uVar1 = 0x400000 / local_20;
    *(uint *)(extraout_RAX_02 + 0x18) = uVar1;
    if (0x400000 < uVar1) {
      uVar1 = 0x400000;
    }
    uVar8 = 0x10000;
    if (0x10000 < uVar1) {
      uVar8 = uVar1;
    }
    *(uint *)(*(int *)(extraout_RAX_02 + 0x48) + 0x1b0) = uVar8;
    local_10 = extraout_RAX_02;
    pvVar7 = extraout_RDI_01;
    if (runtime_writeBarrier._0_4_ != 0) {
      uVar3 = *(undefined8 *)(extraout_RAX_02 + 400);
      runtime_gcWriteBarrier2();
      *extraout_R11_00 = uVar3;
      extraout_R11_00[1] = extraout_RSI;
      local_10 = extraout_RCX;
      pvVar7 = extraout_RDI_02;
    }
    *(undefined ***)(local_10 + 400) = &PTR_main_NewPoolRouter_func1_00ad4e38;
    *(undefined ***)(local_10 + 0x1a8) = &PTR_main_NewPoolRouter_func2_00ad4e40;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99e18,true,pvVar7);
    puVar6 = local_10;
    *extraout_RAX_03 = main_NewPoolRouter_func3;
    puVar2 = extraout_RAX_03;
    pvVar7 = extraout_RDI_03;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier3();
      *extraout_R11_01 = tun;
      extraout_R11_01[1] = extraout_RAX_04;
      extraout_R11_01[2] = extraout_RCX_00;
      puVar2 = extraout_RAX_04;
      pvVar7 = extraout_RDI_04;
    }
    puVar2[1] = tun;
    *(undefined8 **)(puVar6 + 0x1a0) = puVar2;
    uVar1 = *(int *)(local_18 + 0x18) + 1;
    oldPtr = *(void **)(local_18 + 0x10);
    if (*(uint *)(local_18 + 0x20) < uVar1) {
      ~r0_00.cap = in_stack_ffffffffffffff98;
      ~r0_00.array = in_stack_ffffffffffffff88.tab;
      ~r0_00.len = (int)in_stack_ffffffffffffff88.data;
      runtime_growslice(oldPtr,uVar1,*(uint *)(local_18 + 0x20),1,(internal_abi_Type *)&DAT_00a48220
                        ,~r0_00);
      iVar4 = local_18;
      *(undefined8 *)(local_18 + 0x20) = extraout_RCX_01;
      oldPtr = extraout_RAX_05;
      uVar1 = extraout_RBX;
      pvVar7 = extraout_RDI_05;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_02 = extraout_RAX_06;
        extraout_R11_02[1] = extraout_RCX_02;
        oldPtr = extraout_RAX_06;
        uVar1 = extraout_RBX_00;
        pvVar7 = extraout_RDI_06;
      }
      *(void **)(iVar4 + 0x10) = oldPtr;
      puVar6 = local_10;
    }
    *(uint *)(local_18 + 0x18) = uVar1;
    poVar5 = tun;
    if (runtime_writeBarrier._0_4_ != 0) {
      uVar3 = *(undefined8 *)((int)oldPtr + uVar1 * 8 + -8);
      runtime_gcWriteBarrier2();
      *extraout_R11_03 = puVar6;
      extraout_R11_03[1] = uVar3;
      uVar1 = extraout_RBX_01;
      pvVar7 = extraout_RDI_07;
      oldPtr = extraout_RCX_03;
    }
                    /* Unresolved local var: main.Router * r@[???] */
    *(undefined1 **)((int)oldPtr + uVar1 * 8 + -8) = puVar6;
    iVar4 = local_28 + 1;
  }
  if (poVar5 != (os_File *)0x0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99b98,true,pvVar7);
    iVar4 = local_18;
    *extraout_RAX_07 = os___File__Read_fm;
    puVar2 = extraout_RAX_07;
    ~r0_01 = extraout_RCX_04;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier3();
      *extraout_R11_04 = tun;
      extraout_R11_04[1] = extraout_RAX_08;
      extraout_R11_04[2] = extraout_RSI_00;
      puVar2 = extraout_RAX_08;
      ~r0_01 = extraout_RCX_05;
    }
    puVar2[1] = tun;
    *(undefined8 **)(iVar4 + 0x60) = puVar2;
    if (c.NativeTunReadBatch != false) {
                    /* Unresolved local var: error err@[???] */
      main_newTunBatchReader(tun,c.MTU,~r0_01,in_stack_ffffffffffffff88);
      uVar3 = extraout_RAX_09;
      iVar4 = extraout_RBX_02;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_05 = extraout_RAX_10;
        extraout_R11_05[1] = extraout_RSI_01;
        uVar3 = extraout_RAX_10;
        iVar4 = extraout_RBX_03;
      }
      *(undefined8 *)(local_18 + 0x68) = uVar3;
      if (iVar4 != 0) {
        return;
      }
    }
  }
  return;
}

