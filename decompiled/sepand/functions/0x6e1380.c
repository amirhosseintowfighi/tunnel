// rea decompile_all
// name: main.(*NativeServer).web
// address: 0x6e1380
// body: available
// range: 0x6e1380-0x6e1770 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___NativeServer__web(main_NativeServer *n,net_http_ResponseWriter w,net_http_Request *r)

{
  sdword *psVar1;
  uint8 *extraout_RAX;
  char *extraout_RAX_00;
  uint8 *puVar2;
  void *~r0;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  internal_runtime_maps_Map *m;
  undefined8 extraout_RAX_05;
  void *~r0_00;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 *puVar3;
  undefined8 *extraout_RAX_08;
  undefined8 *extraout_RAX_09;
  undefined8 *puVar4;
  undefined8 in_RCX;
  undefined8 uVar5;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  int extraout_RBX;
  undefined8 uVar6;
  undefined8 extraout_RBX_00;
  int i;
  undefined8 *in_RDI;
  undefined *puVar7;
  void *~r0_01;
  void *~r0_02;
  int iVar8;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  int unaff_R14;
  undefined8 uStack0000000000000018;
  undefined8 *puStack0000000000000020;
  string in_stack_ffffffffffffff68;
  string in_stack_ffffffffffffff78;
  int ~r0_len;
  int kind_len;
  int body_len;
  int body_cap;
  uint8 *~r0_ptr;
  uint8 *kind_ptr;
  uint8 *body_ptr;
  internal_runtime_maps_Map *local_18;
  uint8 *local_10;
  
  uStack0000000000000018 = in_RCX;
  puStack0000000000000020 = in_RDI;
                    /* Unresolved local var: int status@[???]
                       Unresolved local var: []uint8 body@[???]
                       Unresolved local var: string kind@[???] */
  while (&local_18 <= *(internal_runtime_maps_Map ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  runtime_mallocgcTinySC2(10,(internal_abi_Type *)&DAT_00a5cfa0,true,puStack0000000000000020);
  extraout_RAX[0] = 0x4e;
  extraout_RAX[1] = 0x6f;
  extraout_RAX[2] = 0x74;
  extraout_RAX[3] = 0x20;
  extraout_RAX[4] = 0x66;
  extraout_RAX[5] = 0x6f;
  extraout_RAX[6] = 0x75;
  extraout_RAX[7] = 0x6e;
  extraout_RAX[8] = 100;
  extraout_RAX[9] = 10;
  psVar1 = (sdword *)*puStack0000000000000020;
  if (((puStack0000000000000020[1] != 3) || ((short)*psVar1 != 0x4547)) ||
     (*(char *)((int)psVar1 + 2) != 'T')) {
    puVar2 = extraout_RAX;
    if (puStack0000000000000020[1] != 4) {
      uVar5 = 0x19;
      uVar6 = 0x194;
      i = 10;
      puVar7 = &DAT_007634b6;
      iVar8 = 10;
      goto LAB_006e14fe;
    }
    if (*psVar1 != 0x44414548) {
      uVar5 = 0x19;
      uVar6 = 0x194;
      i = 10;
      puVar7 = &DAT_007634b6;
      iVar8 = 10;
      goto LAB_006e14fe;
    }
  }
  local_10 = extraout_RAX;
  net_url___URL__RequestURI((net_url_URL *)puStack0000000000000020[2],in_stack_ffffffffffffff68);
  puVar2 = local_10;
  if (extraout_RBX == 1) {
    if (*extraout_RAX_00 == '/') {
      i = (n->cfg).page.len;
      iVar8 = (n->cfg).page.cap;
      uVar6 = 200;
      puVar7 = &DAT_00762d32;
      uVar5 = 0x18;
      puVar2 = (n->cfg).page.array;
    }
    else {
      uVar5 = 0x19;
      uVar6 = 0x194;
      i = 10;
      puVar7 = &DAT_007634b6;
      iVar8 = 10;
    }
  }
  else {
    uVar5 = 0x19;
    uVar6 = 0x194;
    i = 10;
    puVar7 = &DAT_007634b6;
    iVar8 = 10;
  }
LAB_006e14fe:
  local_18 = (internal_runtime_maps_Map *)(*(code *)(r->Proto).str)(uStack0000000000000018);
  net_textproto_CanonicalMIMEHeaderKey(in_stack_ffffffffffffff68,in_stack_ffffffffffffff78);
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,~r0_01);
  extraout_RAX_01[1] = uVar5;
  puVar3 = extraout_RAX_01;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = puVar7;
    puVar3 = extraout_RAX_02;
  }
  *puVar3 = puVar7;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00abc7d0,local_18,in_stack_ffffffffffffff68,~r0);
  extraout_RAX_03[1] = 1;
  extraout_RAX_03[2] = 1;
  puVar4 = extraout_RAX_03;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_00 = puVar3;
    extraout_R11_00[1] = extraout_RCX;
    puVar4 = extraout_RAX_04;
  }
  *puVar4 = puVar3;
  m = (internal_runtime_maps_Map *)(*(code *)(r->Proto).str)(uStack0000000000000018);
  internal_strconv_FormatInt(i,10,in_stack_ffffffffffffff68);
  net_textproto_CanonicalMIMEHeaderKey(in_stack_ffffffffffffff68,in_stack_ffffffffffffff78);
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,~r0_02);
  extraout_RAX_06[1] = extraout_RBX_00;
  puVar3 = extraout_RAX_06;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_01 = extraout_RAX_05;
    puVar3 = extraout_RAX_07;
  }
  *puVar3 = extraout_RAX_05;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00abc7d0,m,in_stack_ffffffffffffff68,~r0_00);
  extraout_RAX_08[1] = 1;
  extraout_RAX_08[2] = 1;
  puVar4 = extraout_RAX_08;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_02 = puVar3;
    extraout_R11_02[1] = extraout_RCX_00;
    puVar4 = extraout_RAX_09;
  }
  *puVar4 = puVar3;
  (*(code *)r->ProtoMajor)(uStack0000000000000018,uVar6);
  if ((puStack0000000000000020[1] != 4) || (*(sdword *)*puStack0000000000000020 != 0x44414548)) {
    (*(code *)(r->Proto).len)(uStack0000000000000018,puVar2,i,iVar8);
  }
  return;
}

