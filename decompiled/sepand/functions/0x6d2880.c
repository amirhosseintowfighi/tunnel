// rea decompile_all
// name: main.NewPolicy
// address: 0x6d2880
// body: available
// range: 0x6d2880-0x6d2cf2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_NewPolicy(__string sources,__string destinations,int mtu,main_Policy *~r0,error ~r1)

{
  undefined8 uVar1;
  net_netip_Addr ip;
  runtime_slice ~r0_00;
  runtime_slice ~r0_01;
  net_netip_Prefix ~r0_02;
  net_netip_Prefix ~r0_03;
  error ~r1_00;
  error ~r1_01;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  int b;
  int extraout_RAX_01;
  void *extraout_RAX_02;
  void *extraout_RAX_03;
  void *pvVar2;
  void *extraout_RAX_04;
  void *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  net_netip_addrDetail *extraout_RCX;
  net_netip_addrDetail *extraout_RCX_00;
  undefined8 extraout_RCX_01;
  int extraout_RCX_02;
  undefined8 extraout_RCX_03;
  int extraout_RCX_04;
  int extraout_RBX;
  int extraout_RBX_00;
  uint uVar3;
  uint extraout_RBX_01;
  uint extraout_RBX_02;
  uint extraout_RBX_03;
  uint extraout_RBX_04;
  int in_RSI;
  int iVar4;
  int iVar5;
  int extraout_RSI;
  undefined8 extraout_RSI_00;
  int iVar6;
  int extraout_RSI_01;
  undefined8 extraout_RSI_02;
  int extraout_RSI_03;
  char cVar7;
  void *in_RDI;
  void *extraout_RDI;
  void *extraout_RDI_00;
  int iVar8;
  int in_R9;
  net_netip_addrDetail *extraout_R9;
  net_netip_addrDetail *extraout_R9_00;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  int unaff_R14;
  net_netip_uint128 in_stack_ffffffffffffff40;
  unique_Handle_net_netip_addrDetail_ in_stack_ffffffffffffff50;
  net_netip_Addr in_stack_ffffffffffffff58;
  internal_abi_ITab *in_stack_ffffffffffffff70;
  void *in_stack_ffffffffffffff78;
  undefined7 in_stack_ffffffffffffff80;
  int local_50;
  main_Policy *local_48;
  undefined1 local_40 [32];
  net_netip_addrDetail *local_20;
  int local_18;
  int *local_10;
  
                    /* Unresolved local var: main.Policy * p@[???] */
  while (local_40 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if ((((~r0 == (main_Policy *)0x0) || (in_RSI == 0)) || (0x1000 < (int)~r0)) ||
     ((0x1000 < in_RSI || (0x20e8 < in_R9 - 0x240U)))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_00[1] = 0x28;
    *extraout_RAX_00 = &DAT_0076c127;
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC6(0x38,(internal_abi_Type *)0xaaa448,true,in_RDI);
  extraout_RAX[6] = in_R9;
                    /* Unresolved local var: int index@[???]
                       Unresolved local var: []string input@[???] */
  local_48 = ~r0;
  local_50 = mtu;
  local_10 = &local_50;
  iVar4 = 0;
  do {
    if (1 < iVar4) {
      return;
    }
    local_18 = *local_10;
    iVar5 = iVar4;
                    /* Unresolved local var: string value@[???] */
    for (iVar8 = local_10[1]; 0 < iVar8; iVar8 = iVar8 + -1) {
      ~r0_02._8_24_ = in_stack_ffffffffffffff58;
      ~r0_02.ip.addr.hi = (uint64)in_stack_ffffffffffffff50.value;
      ~r1_00.data = in_stack_ffffffffffffff78;
      ~r1_00.tab = in_stack_ffffffffffffff70;
                    /* Unresolved local var: error err@[???] */
      net_netip_ParsePrefix((string)in_stack_ffffffffffffff40,~r0_02,~r1_00);
      pvVar2 = extraout_RDI;
      if ((extraout_RSI != 0) || (net_netip_z4.value != extraout_RCX)) {
LAB_006d2c66:
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,pvVar2);
        extraout_RAX_06[1] = 0x1b;
        *extraout_RAX_06 = &DAT_0076453e;
        return;
      }
      cVar7 = (char)extraout_RDI;
      ip.z.value = in_stack_ffffffffffffff50.value;
      ip.addr = in_stack_ffffffffffffff40;
      ~r0_03._24_8_ = in_stack_ffffffffffffff70;
      ~r0_03.ip = in_stack_ffffffffffffff58;
      ~r1_01.data._0_7_ = in_stack_ffffffffffffff80;
      ~r1_01.tab = in_stack_ffffffffffffff78;
      ~r1_01.data._7_1_ = cVar7;
      local_20 = extraout_RCX;
      net_netip_Addr_Prefix(ip,b,~r0_03,~r1_01);
      pvVar2 = extraout_RDI_00;
      if ((extraout_RAX_01 != b) ||
         (((extraout_RBX_00 != extraout_RBX || (extraout_RCX_00 != local_20)) ||
          ((char)extraout_RDI_00 != cVar7)))) goto LAB_006d2c66;
      if (iVar4 == 0) {
        uVar3 = extraout_RAX[1] + 1;
        pvVar2 = (void *)*extraout_RAX;
        if ((uint)extraout_RAX[2] < uVar3) {
          ~r0_00.cap = (int)in_stack_ffffffffffffff50.value;
          ~r0_00.array = (void *)in_stack_ffffffffffffff40.hi;
          ~r0_00.len = in_stack_ffffffffffffff40.lo;
          runtime_growslice(pvVar2,uVar3,extraout_RAX[2],1,(internal_abi_Type *)&DAT_00ac60c0,~r0_00
                           );
          extraout_RAX[2] = extraout_RCX_01;
          pvVar2 = extraout_RAX_02;
          uVar3 = extraout_RBX_01;
          if (runtime_writeBarrier._0_4_ != 0) {
            runtime_gcWriteBarrier2();
            *extraout_R11 = extraout_RAX_03;
            extraout_R11[1] = extraout_RSI_00;
            pvVar2 = extraout_RAX_03;
            uVar3 = extraout_RBX_02;
          }
          *extraout_RAX = pvVar2;
        }
        extraout_RAX[1] = uVar3;
        iVar6 = (uVar3 - 1) * 0x20;
        *(int *)((int)pvVar2 + iVar6) = b;
        *(int *)((int)pvVar2 + iVar6 + 8) = extraout_RBX;
        *(char *)((int)pvVar2 + iVar6 + 0x18) = cVar7;
        iVar5 = iVar4;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar1 = *(undefined8 *)((int)pvVar2 + iVar6 + 0x10);
          runtime_gcWriteBarrier2();
          *extraout_R11_00 = extraout_R9;
          extraout_R11_00[1] = uVar1;
          iVar6 = extraout_RSI_01;
          local_20 = extraout_R9;
          iVar5 = extraout_RCX_02;
        }
        *(net_netip_addrDetail **)((int)pvVar2 + iVar6 + 0x10) = local_20;
      }
      else {
        uVar3 = extraout_RAX[4] + 1;
        pvVar2 = (void *)extraout_RAX[3];
        if ((uint)extraout_RAX[5] < uVar3) {
          ~r0_01.cap = (int)in_stack_ffffffffffffff50.value;
          ~r0_01.array = (void *)in_stack_ffffffffffffff40.hi;
          ~r0_01.len = in_stack_ffffffffffffff40.lo;
          runtime_growslice(pvVar2,uVar3,extraout_RAX[5],1,(internal_abi_Type *)&DAT_00ac60c0,~r0_01
                           );
          extraout_RAX[5] = extraout_RCX_03;
          pvVar2 = extraout_RAX_04;
          uVar3 = extraout_RBX_03;
          if (runtime_writeBarrier._0_4_ != 0) {
            runtime_gcWriteBarrier2();
            *extraout_R11_01 = extraout_RAX_05;
            extraout_R11_01[1] = extraout_RSI_02;
            pvVar2 = extraout_RAX_05;
            uVar3 = extraout_RBX_04;
          }
          extraout_RAX[3] = pvVar2;
        }
        extraout_RAX[4] = uVar3;
        iVar6 = (uVar3 - 1) * 0x20;
        *(int *)((int)pvVar2 + iVar6) = b;
        *(int *)((int)pvVar2 + iVar6 + 8) = extraout_RBX;
        *(char *)((int)pvVar2 + iVar6 + 0x18) = cVar7;
        iVar5 = iVar4;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar1 = *(undefined8 *)((int)pvVar2 + iVar6 + 0x10);
          runtime_gcWriteBarrier2();
          *extraout_R11_02 = extraout_R9_00;
          extraout_R11_02[1] = uVar1;
          iVar6 = extraout_RSI_03;
          local_20 = extraout_R9_00;
          iVar5 = extraout_RCX_04;
        }
        *(net_netip_addrDetail **)((int)pvVar2 + iVar6 + 0x10) = local_20;
      }
      local_18 = local_18 + 0x10;
    }
    local_10 = local_10 + 3;
    iVar4 = iVar5 + 1;
  } while( true );
}

